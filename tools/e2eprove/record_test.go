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
