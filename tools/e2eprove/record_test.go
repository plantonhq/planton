package main

import (
	"testing"

	"github.com/plantonhq/planton/e2e/framework/runner"
)

func TestAKindIsProvenOnlyWhenEveryProvingScenarioPassed(t *testing.T) {
	results := []runner.ProveResult{
		{Kind: "awss3bucket", Scenario: "minimal", Passed: true},
		{Kind: "awss3bucket", Scenario: "expects-failure", Excluded: "the scenario expects its deploy to fail"},
		{Kind: "awsrdsinstance", Scenario: "minimal", Passed: true},
		{Kind: "awsrdsinstance", Scenario: "full", FailedPhase: "DEPLOY", RefusedPermission: "rds:AddTagsToResource", RefusalKind: "plain"},
		{Kind: "awsvpc", Scenario: "minimal", FailedPhase: "VERIFY-RES", Error: "the VPC has no flow logs"},
		{Kind: "awsalb", Scenario: "only", Excluded: "the scenario deploys as declared-minus:x"},
	}
	got := map[string]*kindOutcome{}
	for _, o := range outcomes(results) {
		got[o.kind] = o
	}
	if o := got["awss3bucket"]; len(o.proved) != 1 || len(o.failures) != 0 {
		t.Fatalf("awss3bucket: an excluded scenario must not count against a kind %+v", o)
	}
	if o := got["awsrdsinstance"]; len(o.failures) != 1 || o.failures[0].RefusedPermission != "rds:AddTagsToResource" {
		t.Fatalf("awsrdsinstance: one refused scenario keeps the kind unproven %+v", o)
	}
	if o := got["awsalb"]; len(o.proved) != 0 || len(o.failures) != 0 {
		t.Fatalf("awsalb: a kind with only excluded scenarios is neither proven nor failed %+v", o)
	}
}

func TestTheImportProofTakesTheWorstScenario(t *testing.T) {
	proved := []runner.ProveResult{
		{Import: runner.ProveImportResult{Result: "round_tripped", Attributes: []string{"vpc_id"}}},
		{Import: runner.ProveImportResult{Result: "failed", Reason: "plan after re-import updates tags"}},
	}
	if got := importProof(proved, "r1"); got.GetResult().String() != "failed" || got.GetReason() == "" {
		t.Fatalf("a failed round-trip in any scenario must fail the kind's import proof, got %+v", got)
	}
}

func TestUncommittedWorkSkipsKindsAndRefusesOnlyWhatEveryLaneCompiles(t *testing.T) {
	compiled := map[string]bool{
		"catalog/kubernetes/aa_e2e/verify/verifier.go": true,
		"e2e/kubernetes_test.go":                       true,
	}
	state, err := sortUncommitted([]string{
		"catalog/kubernetes/kuberneteshttproute/v1alpha1/spec.proto",
		"catalog/kubernetes/kuberneteshttproute/iac/tf/main.tf",
		"catalog/kubernetes/kubernetesmongodbbackup/README.md",
		"catalog/gcp/gcpgkeworkloadidentitybinding/v1alpha1/spec.pb.go",
		"catalog/kubernetes/gateway_api.proto",
		"catalog/kubernetes/aa_e2e/realcluster/README.md",
	}, compiled, "kubernetes")
	if err != nil {
		t.Fatalf("nothing every lane compiles is dirty, yet the run was refused: %v", err)
	}
	if got := state.dirtyKinds; len(got) != 2 || got[0] != "kuberneteshttproute" || got[1] != "kubernetesmongodbbackup" {
		t.Fatalf("the provider's dirty kinds are skipped, another provider's ignored; got %v", got)
	}
	if len(state.noted) != 2 {
		t.Fatalf("a root .proto and an aa_ README are noted, never refused; got %v", state.noted)
	}
	if _, err := sortUncommitted([]string{"catalog/kubernetes/aa_e2e/verify/verifier.go"}, compiled, "kubernetes"); err == nil {
		t.Fatal("a dirty Go file every lane compiles must refuse the run")
	}
}

func TestLanePatternsMatchTheKindsTestsInGoCase(t *testing.T) {
	if got := testPattern(nil); got != "_(Terraform|Tofu)$" {
		t.Fatalf("every kind: got %q", got)
	}
	if got := testPattern([]string{"kubernetescertmanager", "kuberneteskeda"}); got != "(?i)^Test(kubernetescertmanager|kuberneteskeda)_(Terraform|Tofu)$" {
		t.Fatalf("named kinds: got %q", got)
	}
}
