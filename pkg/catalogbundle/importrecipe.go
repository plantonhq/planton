package catalogbundle

import (
	"fmt"
	"path/filepath"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"

	kindv1 "github.com/plantonhq/planton/iac/catalogkindimportmap/v1"
	providerv1 "github.com/plantonhq/planton/iac/providerimportcatalog/v1"
	"github.com/plantonhq/planton/pkg/downloads/modulefiles"
	"github.com/plantonhq/planton/pkg/iac/importmap"
	"github.com/plantonhq/planton/pkg/protobufyaml"
)

// importRecipesPrefix holds one CatalogKindImportRecipe per kind with an
// import map: importrecipes/<provider>/<kind>.yaml, joined from the kind's
// catalog/<provider>/<kind>/iac/import-map.yaml and its provider's
// aa_import/catalog.yaml rows. A platform resolves import IDs from it, at the
// catalog release it deploys.
const importRecipesPrefix = "importrecipes/"

// ImportRecipeFrom joins a kind's import recipe from one tree: its import map,
// the provider rows for the resource types its OpenTofu module declares, and
// the value names a person may give (with those read from a cluster Secret
// named apart). Nil when the kind has no import map. It reads the same inputs
// ImportRecipeDigest names, so a proof's recipe digest vouches for this recipe.
func ImportRecipeFrom(src modulefiles.Source, provider, kindDir string) (*kindv1.CatalogKindImportRecipe, error) {
	return newRecipeReader(src).recipe(provider, kindDir)
}

// recipe joins one kind's recipe through the reader's provider cache.
func (r *recipeReader) recipe(provider, kindDir string) (*kindv1.CatalogKindImportRecipe, error) {
	inputs, err := r.inputs(provider, kindDir)
	if err != nil || inputs == nil {
		return nil, err
	}
	kindMap := &kindv1.CatalogKindImportMap{}
	if err := protobufyaml.LoadYamlBytes(inputs.kindMap, kindMap); err != nil {
		return nil, fmt.Errorf("catalog/%s/%s/iac/import-map.yaml does not parse: %w", provider, kindDir, err)
	}
	var rows []*providerv1.ResourceTypeImportId
	for _, moduleType := range inputs.moduleTypes {
		rows = append(rows, inputs.rows[moduleType]...)
	}
	return importmap.NewRecipe(kindMap, rows), nil
}

// collectImportRecipes packs one recipe per kind with an import map,
// rendered through protojson and the yaml lineage the catalog loads through,
// so it reads back against its schema exactly. Underscore-prefixed catalog
// directories never ship kind cargo.
func collectImportRecipes(catalogDir string, entries map[string][]byte) error {
	repoRoot, err := filepath.Abs(filepath.Dir(catalogDir))
	if err != nil {
		return err
	}
	matches, err := filepath.Glob(filepath.Join(catalogDir, "*", "*", "iac", "import-map.yaml"))
	if err != nil {
		return err
	}
	reader := newRecipeReader(modulefiles.WorkingTree(repoRoot))
	for _, match := range matches {
		kindPath := filepath.Dir(filepath.Dir(match))
		kindDir := filepath.Base(kindPath)
		provider := filepath.Base(filepath.Dir(kindPath))
		if strings.HasPrefix(provider, "_") {
			continue
		}
		recipe, err := reader.recipe(provider, kindDir)
		if err != nil {
			return err
		}
		asJSON, err := protojson.MarshalOptions{UseProtoNames: true}.Marshal(recipe)
		if err != nil {
			return fmt.Errorf("rendering %s/%s's import recipe: %w", provider, kindDir, err)
		}
		content, err := protobufyaml.JSONToYAML(asJSON)
		if err != nil {
			return fmt.Errorf("rendering %s/%s's import recipe: %w", provider, kindDir, err)
		}
		entries[importRecipesPrefix+provider+"/"+kindDir+".yaml"] = content
	}
	return nil
}
