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
	kindPath := "catalog/" + provider + "/" + kindDir
	recipe, err := src.Read(kindPath + "/iac/import-map.yaml")
	if err != nil {
		// No recipe (or none in this tree): the kind has nothing to digest.
		return "", nil
	}
	tracked, err := src.Tracked(kindPath + "/iac/tf")
	if err != nil {
		return "", err
	}
	var sources [][]byte
	for _, path := range tracked {
		if strings.HasSuffix(path, ".tf") && !strings.Contains(strings.TrimPrefix(path, kindPath+"/iac/tf/"), "/") {
			content, err := src.Read(path)
			if err != nil {
				return "", err
			}
			sources = append(sources, content)
		}
	}
	types := importmap.ResourceTypesIn(sources...)
	sort.Strings(types)

	rows := map[string][]byte{}
	if raw, err := src.Read("catalog/" + provider + "/aa_import/catalog.yaml"); err == nil {
		catalog := &providerv1.ProviderImportCatalog{}
		if err := protobufyaml.LoadYamlBytes(raw, catalog); err != nil {
			return "", err
		}
		for _, row := range catalog.GetSpec().GetResourceTypes() {
			encoded, err := proto.MarshalOptions{Deterministic: true}.Marshal(row)
			if err != nil {
				return "", err
			}
			rows[row.GetTerraformType()] = append(rows[row.GetTerraformType()], encoded...)
		}
	}

	h := sha256.New()
	h.Write(recipe)
	for _, t := range types {
		h.Write([]byte{0})
		h.Write([]byte(t))
		h.Write([]byte{0})
		h.Write(rows[t])
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
