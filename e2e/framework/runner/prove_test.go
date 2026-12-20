package runner

import (
	"testing"

	kindv1 "github.com/plantonhq/planton/iac/catalogkindimportmap/v1"
	"github.com/plantonhq/planton/pkg/iac/importmap"
)

func adoptionMap(whereToFind string) *kindv1.CatalogKindImportMap {
	return &kindv1.CatalogKindImportMap{Spec: &kindv1.CatalogKindImportMapSpec{Values: []*kindv1.ImportValue{
		{Name: "bucket", Derivations: []*kindv1.ImportValueDerivation{
			{Source: &kindv1.ImportValueDerivation_FromMetadataName{FromMetadataName: true}}}},
		{Name: "association_id", WhereToFind: whereToFind, Derivations: []*kindv1.ImportValueDerivation{
			{Source: &kindv1.ImportValueDerivation_FromOutput{FromOutput: "association_id"}}}},
	}}}
}

func TestAnAdoptionSuppliesOnlyWhatAPersonCanRead(t *testing.T) {
	full := importmap.ResolveContext{MetadataName: "logs", Outputs: map[string]string{"association_id": "assoc-1"}}
	adoption, attributes, err := adoptionContext(adoptionMap("S3 console -> the bucket's association id."), []string{"bucket", "association_id"}, full)
	if err != nil {
		t.Fatal(err)
	}
	if adoption.Outputs != nil {
		t.Fatal("an adoption must not see Planton's outputs")
	}
	if len(attributes) != 1 || attributes[0] != "association_id" {
		t.Fatalf("attributes %v, want [association_id]", attributes)
	}
	resolved, unresolved := importmap.ResolveValues(adoptionMap("x"), []string{"bucket", "association_id"}, adoption)
	if len(unresolved) != 0 || resolved["bucket"] != "logs" || resolved["association_id"] != "assoc-1" {
		t.Fatalf("resolved %v, unresolved %v", resolved, unresolved)
	}
}

func TestAnAdoptionRefusesAValueOnlyAPlantonOutputGives(t *testing.T) {
	full := importmap.ResolveContext{MetadataName: "logs", Outputs: map[string]string{"association_id": "assoc-1"}}
	if _, _, err := adoptionContext(adoptionMap(""), []string{"bucket", "association_id"}, full); err == nil {
		t.Fatal("a value with no where_to_find and no non-output derivation must fail the adoption")
	}
}

func TestProveModeDeploysAsTheDeclaredIdentityWhenNoneIsNamed(t *testing.T) {
	t.Setenv(ProveEnvVar, "1")
	if got := proveIdentitySpec(""); got != "declared" {
		t.Fatalf("got %q, want declared", got)
	}
	if got := proveIdentitySpec("declared-minus:/pods:create"); got != "declared-minus:/pods:create" {
		t.Fatalf("a scenario's own identity must stand, got %q", got)
	}
	t.Setenv(ProveEnvVar, "")
	if got := proveIdentitySpec(""); got != "" {
		t.Fatalf("outside prove mode an unnamed identity stays the harness's, got %q", got)
	}
}
