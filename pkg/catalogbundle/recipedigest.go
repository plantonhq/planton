package catalogbundle

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"

	providerv1 "github.com/plantonhq/planton/iac/providerimportcatalog/v1"
	"github.com/plantonhq/planton/pkg/downloads/modulefiles"
	"github.com/plantonhq/planton/pkg/iac/importmap"
	"github.com/plantonhq/planton/pkg/protobufyaml"
)

// ImportRecipeDigest names a kind's import recipe as it stands in the
// working tree: its import-map.yaml and the rows of its provider's import
// catalog for the resource types its OpenTofu module declares (the id
// formats the map fills). Empty when the kind has no recipe. A proof
// records the digest it round-tripped, so a change to its own recipe makes
// it stale, while rows for other kinds' types do not.
func ImportRecipeDigest(catalogDir, provider, kindDir string) (string, error) {
	root, err := filepath.Abs(filepath.Dir(catalogDir))
	if err != nil {
		return "", err
	}
	return ImportRecipeDigestFrom(modulefiles.WorkingTree(root), provider, kindDir)
}

// ImportRecipeDigestFrom computes ImportRecipeDigest from any source of the
// repository's files: the working tree, or one commit's tree.
func ImportRecipeDigestFrom(src modulefiles.Source, provider, kindDir string) (string, error) {
	inputs, err := newRecipeReader(src).inputs(provider, kindDir)
	if err != nil || inputs == nil {
		return "", err
	}
	h := sha256.New()
	h.Write(inputs.kindMap)
	for _, t := range inputs.moduleTypes {
		h.Write([]byte{0})
		h.Write([]byte(t))
		h.Write([]byte{0})
		for _, row := range inputs.rows[t] {
			encoded, err := proto.MarshalOptions{Deterministic: true}.Marshal(row)
			if err != nil {
				return "", err
			}
			h.Write(encoded)
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// recipeInputs is what a kind's import recipe is made of, read from one tree:
// its import-map.yaml as authored, the resource types its OpenTofu module
// declares (sorted), and its provider catalog's rows keyed by terraform_type.
type recipeInputs struct {
	kindMap     []byte
	moduleTypes []string
	rows        map[string][]*providerv1.ResourceTypeImportId
}

// recipeReader reads kinds' recipe inputs from one tree, parsing each
// provider's import catalog once however many of its kinds are read.
type recipeReader struct {
	src      modulefiles.Source
	catalogs map[string]map[string][]*providerv1.ResourceTypeImportId
}

func newRecipeReader(src modulefiles.Source) *recipeReader {
	return &recipeReader{src: src, catalogs: map[string]map[string][]*providerv1.ResourceTypeImportId{}}
}

// inputs reads a kind's recipe inputs; nil when the kind has no import map in
// this tree. The digest and the bundled recipe both read through it, so the
// recipe a platform imports with is exactly the one a proof's digest names.
func (r *recipeReader) inputs(provider, kindDir string) (*recipeInputs, error) {
	kindPath := "catalog/" + provider + "/" + kindDir
	kindMap, err := r.src.Read(kindPath + "/iac/import-map.yaml")
	if err != nil {
		// No recipe (or none in this tree): the kind has nothing to read.
		return nil, nil
	}
	tracked, err := r.src.Tracked(kindPath + "/iac/tf")
	if err != nil {
		return nil, err
	}
	var sources [][]byte
	for _, path := range tracked {
		if strings.HasSuffix(path, ".tf") && !strings.Contains(strings.TrimPrefix(path, kindPath+"/iac/tf/"), "/") {
			content, err := r.src.Read(path)
			if err != nil {
				return nil, err
			}
			sources = append(sources, content)
		}
	}
	types := importmap.ResourceTypesIn(sources...)
	sort.Strings(types)

	rows, err := r.providerRows(provider)
	if err != nil {
		return nil, err
	}
	return &recipeInputs{kindMap: kindMap, moduleTypes: types, rows: rows}, nil
}

// providerRows returns a provider's import catalog rows keyed by
// terraform_type, parsed once; empty when the provider has no catalog.
func (r *recipeReader) providerRows(provider string) (map[string][]*providerv1.ResourceTypeImportId, error) {
	if rows, ok := r.catalogs[provider]; ok {
		return rows, nil
	}
	rows := map[string][]*providerv1.ResourceTypeImportId{}
	if raw, err := r.src.Read("catalog/" + provider + "/aa_import/catalog.yaml"); err == nil {
		catalog := &providerv1.ProviderImportCatalog{}
		if err := protobufyaml.LoadYamlBytes(raw, catalog); err != nil {
			return nil, err
		}
		for _, row := range catalog.GetSpec().GetResourceTypes() {
			rows[row.GetTerraformType()] = append(rows[row.GetTerraformType()], row)
		}
	}
	r.catalogs[provider] = rows
	return rows, nil
}
