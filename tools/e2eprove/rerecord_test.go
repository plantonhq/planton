package main

import "testing"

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
