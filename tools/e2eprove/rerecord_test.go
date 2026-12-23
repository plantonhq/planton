package main

import (
	"testing"

	"github.com/plantonhq/planton/e2e/framework/runner"
)

func TestARecordFromAFinishedRunKeepsOnlyTheReasonsForKindsThatNeverStarted(t *testing.T) {
	earlier := []skippedEntry{
		{Kind: "a", Reason: "uncommitted edits by another session; prove it once they land"},
		{Kind: "b", Reason: "Not run live: deferred"},
		{Kind: "c", Reason: "its proof could not be recorded: unknown field"},
		{Kind: "d", Scenario: "s", Reason: "needs environment variables that are unset"},
		{Kind: "e", Reason: "no OpenTofu lane wrote a result; lanes.jsonl says why"},
	}
	kept := notStarted(earlier, map[string]bool{"c": true, "d": true})
	if len(kept) != 2 || kept[0].Kind != "a" || kept[1].Kind != "b" {
		t.Fatalf("kept %v", kept)
	}
}

func TestAResultForAScenarioTheLaneShouldNotRunIsSetAside(t *testing.T) {
	o := &kindOutcome{kind: "k", ran: map[string]bool{"minimal": true, "pulumi-only": true},
		proved:   []runner.ProveResult{{Kind: "k", Scenario: "minimal", Passed: true}},
		failures: []runner.ProveResult{{Kind: "k", Scenario: "pulumi-only"}}}
	owed := []owedScenario{{name: "minimal"}, {name: "pulumi-only", skip: "the scenario does not run on OpenTofu"}}
	unfinished, skips := reconcile(o, owed, laneAccount{})
	if len(o.failures) != 0 || len(o.proved) != 1 || len(unfinished) != 0 || len(skips) != 1 {
		t.Fatalf("failures %v proved %v unfinished %v skips %v", o.failures, o.proved, unfinished, skips)
	}
}

func TestAnImportIsNotCreditedToARecipeThatChangedAfterItsRun(t *testing.T) {
	proved := []runner.ProveResult{{Kind: "k", Scenario: "minimal", Passed: true, RecipeDigest: "old",
		Import: runner.ProveImportResult{Result: "round_tripped", Attributes: []string{"id"}}}}
	if got := importProof(proved, "new"); got.GetResult().String() != "not_attempted" || got.GetReason() == "" {
		t.Fatalf("got %v", got)
	}
	if got := importProof(proved, "old"); got.GetResult().String() != "round_tripped" {
		t.Fatalf("same recipe: got %v", got)
	}
}
