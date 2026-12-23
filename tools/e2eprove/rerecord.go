package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"sigs.k8s.io/yaml"

	"github.com/plantonhq/planton/e2e/framework/runner"
)

// recordFrom records a finished run again from its folder: the lane results
// and lanes.jsonl it left, read by this build of the recorder. Every check of
// a fresh run's record applies -- each owed scenario must have finished, and
// a kind whose module moved since its lane started is skipped -- so it proves
// exactly what the run ran. It is how a run whose recorder could not read a
// file the tree gained while the run waited (a catalog field newer than the
// binary) is recorded without running its lanes again. The run's own queues
// are kept beside the new ones as *.before-rerecord.yaml.
func recordFrom(root, provider, runDir string, kinds []string) (string, error) {
	results, err := readResults(filepath.Join(runDir, "results"))
	if err != nil {
		return "", err
	}
	if len(kinds) > 0 {
		// --kinds limits the record to those kinds: no other kind's proof is
		// touched.
		var only []runner.ProveResult
		for _, r := range results {
			if contains(kinds, r.Kind) {
				only = append(only, r)
			}
		}
		results = only
	}
	if len(kinds) == 0 {
		for _, o := range outcomes(results) {
			kinds = append(kinds, o.kind)
		}
		sort.Strings(kinds)
	}
	var skipped []skippedEntry
	if raw, err := os.ReadFile(filepath.Join(runDir, "skipped.yaml")); err == nil {
		var earlier []skippedEntry
		if yaml.Unmarshal(raw, &earlier) == nil {
			ran := map[string]bool{}
			for _, o := range outcomes(results) {
				ran[o.kind] = true
			}
			skipped = notStarted(earlier, ran)
		}
	}
	for _, name := range []string{"refused.yaml", "broken.yaml", "skipped.yaml"} {
		path := filepath.Join(runDir, name)
		if raw, err := os.ReadFile(path); err == nil {
			if err := os.WriteFile(strings.TrimSuffix(path, ".yaml")+".before-rerecord.yaml", raw, 0o644); err != nil {
				return "", err
			}
		}
	}
	return record(runAccount{root: root, provider: provider, runDir: runDir, results: results, kinds: kinds, skipped: skipped})
}

// recordWithCurrentRecorder records a run with the recorder the tree holds
// now, when the tree's commit moved while the run waited and ran: the binary
// doing the recording was compiled before the move and may not read what the
// tree now holds. It runs `go run ./tools/e2eprove --record-from`.
func recordWithCurrentRecorder(root, provider, runDir string, kinds []string) error {
	args := []string{"run", "./tools/e2eprove", "--repo", root, "--provider", provider, "--record-from", runDir}
	if len(kinds) > 0 {
		args = append(args, "--kinds", strings.Join(kinds, ","))
	}
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("recording with the tree's current recorder: %w", err)
	}
	return nil
}

// headCommit is the checkout's current commit, or "" when git cannot say.
func headCommit(root string) string {
	out, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// notStarted keeps the reasons a run gave for kinds it never started (no lane
// result at all); everything about the kinds that ran is derived again from
// their results.
func notStarted(earlier []skippedEntry, ran map[string]bool) []skippedEntry {
	var kept []skippedEntry
	for _, s := range earlier {
		if s.Scenario == "" && !ran[s.Kind] && !strings.HasPrefix(s.Reason, "no OpenTofu lane wrote a result") {
			kept = append(kept, s)
		}
	}
	return kept
}

// writeSkipped writes the kinds a run never started, so a recorder started
// later (recordWithCurrentRecorder) carries their reasons.
func writeSkipped(runDir string, skipped []skippedEntry) error {
	body, err := yaml.Marshal(skipped)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(runDir, "skipped.yaml"), body, 0o644)
}
