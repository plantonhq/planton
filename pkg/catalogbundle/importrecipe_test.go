package catalogbundle

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	kindv1 "github.com/plantonhq/planton/iac/catalogkindimportmap/v1"
	"github.com/plantonhq/planton/pkg/downloads/modulefiles"
	"github.com/plantonhq/planton/pkg/iac/importmap"
	"github.com/plantonhq/planton/pkg/protobufyaml"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// A kind's recipe carries its map, the rows of exactly its module's types,
// and the names a person may give, with the Secret-derived ones named apart.
func TestAKindsImportRecipeJoinsItsMapAndItsOwnRows(t *testing.T) {
	src := modulefiles.WorkingTree(repoRoot(t))

	recipe, err := ImportRecipeFrom(src, "aws", "awss3bucket")
	if err != nil || recipe == nil {
		t.Fatalf("ImportRecipeFrom(awss3bucket) = %v, %v", recipe, err)
	}
	var types []string
	for _, row := range recipe.GetResourceTypes() {
		types = append(types, row.GetTerraformType())
		if !strings.HasPrefix(row.GetTerraformType(), "aws_s3_bucket") {
			t.Errorf("the S3 recipe carries another kind's row: %s", row.GetTerraformType())
		}
	}
	if len(types) == 0 || recipe.GetMap() == nil || len(recipe.GetValueNames()) == 0 {
		t.Fatalf("the S3 recipe is incomplete: types %v, values %v", types, recipe.GetValueNames())
	}
	if len(recipe.GetSecretDerivedNames()) != 0 {
		t.Errorf("S3 reads no Secret; got %v", recipe.GetSecretDerivedNames())
	}

	nats, err := ImportRecipeFrom(src, "kubernetes", "kubernetesnats")
	if err != nil || nats == nil {
		t.Fatalf("ImportRecipeFrom(kubernetesnats) = %v, %v", nats, err)
	}
	if !reflect.DeepEqual(nats.GetSecretDerivedNames(), []string{"password_value"}) {
		t.Errorf("NATS's user passwords are read from its Secret; got %v", nats.GetSecretDerivedNames())
	}

	none, err := ImportRecipeFrom(src, "aws", "no-such-kind")
	if err != nil || none != nil {
		t.Errorf("a kind with no map has no recipe; got %v, %v", none, err)
	}
}

// Every kind with an import map ships a recipe that answers every resource
// type its module declares, and the bundled bytes read back to that recipe.
func TestEveryImportMapShipsARecipeThatReadsBack(t *testing.T) {
	root := repoRoot(t)
	entries := map[string][]byte{}
	if err := collectImportRecipes(filepath.Join(root, "catalog"), entries); err != nil {
		t.Fatalf("collectImportRecipes: %v", err)
	}
	discovered, err := importmap.DiscoverCatalogKindImportMaps(root)
	if err != nil {
		t.Fatal(err)
	}
	reader := newRecipeReader(modulefiles.WorkingTree(root))
	maps := 0
	for provider, kinds := range discovered {
		if strings.HasPrefix(provider, "_") {
			continue
		}
		for _, kindDir := range kinds {
			maps++
			name := importRecipesPrefix + provider + "/" + kindDir + ".yaml"
			content, ok := entries[name]
			if !ok {
				t.Errorf("%s/%s has an import map but ships no recipe", provider, kindDir)
				continue
			}
			recipe := &kindv1.CatalogKindImportRecipe{}
			if err := protobufyaml.LoadYamlBytes(content, recipe); err != nil {
				t.Errorf("%s does not read back: %v", name, err)
				continue
			}
			inputs, err := reader.inputs(provider, kindDir)
			if err != nil {
				t.Fatal(err)
			}
			covered := map[string]bool{}
			for _, row := range recipe.GetResourceTypes() {
				covered[row.GetTerraformType()] = true
			}
			for _, moduleType := range inputs.moduleTypes {
				if !covered[moduleType] {
					t.Errorf("%s/%s: its module declares %s, which its recipe has no row for", provider, kindDir, moduleType)
				}
			}
		}
	}
	if maps == 0 || len(entries) != maps {
		t.Errorf("recipes shipped %d for %d import maps", len(entries), maps)
	}
}
