package runner

import (
	"strings"
	"testing"

	"github.com/pkg/errors"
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
	adoption, attributes, err := adoptionContext(adoptionMap("S3 console -> the bucket's association id."), "{bucket}/{association_id}", []string{"bucket", "association_id"}, full, nil)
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
	if _, _, err := adoptionContext(adoptionMap(""), "{bucket}/{association_id}", []string{"bucket", "association_id"}, full, nil); err == nil {
		t.Fatal("a value with no where_to_find and no non-output derivation must fail the adoption")
	}
}

func TestAnAdoptionReadsAValueWithNoOutputFromTheDeployedResource(t *testing.T) {
	full := importmap.ResolveContext{MetadataName: "logs"}
	m := adoptionMap("S3 console -> the bucket's association id.")
	deployed := map[string]interface{}{"id": "logs/assoc-7"}
	adoption, attributes, err := adoptionContext(m, "{bucket}/{association_id}", []string{"bucket", "association_id"}, full, deployed)
	if err != nil {
		t.Fatal(err)
	}
	if len(attributes) != 1 || adoption.Supplied["association_id"] != "assoc-7" {
		t.Fatalf("attributes %v, supplied %v", attributes, adoption.Supplied)
	}
	byName := map[string]interface{}{"id": "unrelated", "association_id": "assoc-8"}
	adoption, _, err = adoptionContext(m, "{bucket}/{association_id}", []string{"bucket", "association_id"}, full, byName)
	if err != nil || adoption.Supplied["association_id"] != "assoc-8" {
		t.Fatalf("an attribute of the same name must serve: %v %v", err, adoption.Supplied)
	}
	_, _, err = adoptionContext(m, "{bucket}/{association_id}", []string{"bucket", "association_id"}, full, map[string]interface{}{"arn": "x"})
	if err == nil || !strings.Contains(err.Error(), "have a where_to_find") {
		t.Fatalf("an unreadable value with a where_to_find must say so, got %v", err)
	}
}

func TestAnAdoptionLeavesAnEmptyOptionalPartEmpty(t *testing.T) {
	m := &kindv1.CatalogKindImportMap{Spec: &kindv1.CatalogKindImportMapSpec{Values: []*kindv1.ImportValue{
		{Name: "bucket", Derivations: []*kindv1.ImportValueDerivation{
			{Source: &kindv1.ImportValueDerivation_FromMetadataName{FromMetadataName: true}}}},
		{Name: "condition_title", WhereToFind: "the grant's condition title, if it has one", Derivations: []*kindv1.ImportValueDerivation{
			{Source: &kindv1.ImportValueDerivation_FromOutput{FromOutput: "condition_title"}}}},
	}}}
	format := "{bucket}[ {condition_title}]"
	adoption, attributes, err := adoptionContext(m, format, importmap.Placeholders(format), importmap.ResolveContext{MetadataName: "logs"}, map[string]interface{}{"id": "logs"})
	if err != nil || len(attributes) != 0 || adoption.Supplied["condition_title"] != "" {
		t.Fatalf("an unconditioned grant must adopt with nothing asked: %v %v", err, attributes)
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

func TestAFailedImportsReasonIsItsErrorLine(t *testing.T) {
	text := "importing x: exit status 1\n\x1b[31m╷\x1b[0m\n\x1b[31m│\x1b[0m \x1b[1m\x1b[31mError: \x1b[0mCannot import non-existent remote object\n\x1b[31m│\x1b[0m\n\x1b[31m│\x1b[0m While attempting to import an existing object to \"digitalocean_spaces_bucket.main\"\n\x1b[31m╵\x1b[0m"
	got := errorReason(text, 4)
	if !strings.HasPrefix(got, "Error: Cannot import non-existent remote object") || strings.Contains(got, "\x1b") {
		t.Fatalf("got %q", got)
	}
}

func TestAnAdoptionReadsTheOneUnreadValueFromTheResourcesID(t *testing.T) {
	m := &kindv1.CatalogKindImportMap{Spec: &kindv1.CatalogKindImportMapSpec{Values: []*kindv1.ImportValue{
		{Name: "domain_name", Derivations: []*kindv1.ImportValueDerivation{
			{Source: &kindv1.ImportValueDerivation_FromMetadataName{FromMetadataName: true}}}},
		{Name: "api_mapping_id", WhereToFind: "API Gateway console -> Custom domain names -> API mappings", Derivations: []*kindv1.ImportValueDerivation{
			{Source: &kindv1.ImportValueDerivation_FromOutput{FromOutput: "api_mapping_id"}}}},
	}}}
	format := "{api_mapping_id}/{domain_name}"
	adoption, _, err := adoptionContext(m, format, importmap.Placeholders(format), importmap.ResolveContext{MetadataName: "api.example.com"}, map[string]interface{}{"id": "abc123"})
	if err != nil || adoption.Supplied["api_mapping_id"] != "abc123" {
		t.Fatalf("the one unread value comes from the resource's id: %v %v", err, adoption.Supplied)
	}
}

func TestARefusedRecreateOfANotImportableTypeReadsAsNotAdoptable(t *testing.T) {
	output := "Error: Error creating Dataproc cluster: googleapi: Error 409: Already exists: Failed to create cluster\n\n  with google_dataproc_cluster.this,\n  on main.tf line 4"
	refused := refusedRecreate(output, map[string]string{"google_dataproc_cluster.this": " Google's provider ships no importer. "})
	if refused == nil || refused.Error() != "google_dataproc_cluster.this cannot be adopted: Google's provider ships no importer." {
		t.Fatalf("got %v", refused)
	}
	if refusedRecreate("Error: something else\n  with google_storage_bucket.b,", map[string]string{"google_dataproc_cluster.this": "x"}) != nil {
		t.Fatal("a failure on another address is not a refused re-create")
	}
}

func TestAnUnreadableImportCatalogIsABrokenLaneNotAFailedImport(t *testing.T) {
	var err error = &importInputsUnreadableError{err: errors.New(`loading provider import catalog for aws: unknown field "cloud_assigns_id"`)}
	var unreadable *importInputsUnreadableError
	if !errors.As(err, &unreadable) || !strings.Contains(err.Error(), "re-run the kind") {
		t.Fatalf("got %v", err)
	}
}

func TestADestroyCutOffByTheMachinesOwnNetworkIsRunAgain(t *testing.T) {
	if !transientEngineError(errors.New("Error: deleting X: dial tcp 1.2.3.4:443: connect: network is unreachable")) {
		t.Fatal("a dropped network is transient")
	}
	if transientEngineError(errors.New("AccessDenied: not authorized to perform iam:DeleteRole")) {
		t.Fatal("a refusal is the cloud's answer, not transient")
	}
	if leftoverFixtureHint(errors.New("EntityAlreadyExists: Role with name x already exists.")) == "" {
		t.Fatal("an existing fixture names its likely cause")
	}
}
