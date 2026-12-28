package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/plantonhq/planton/e2e/framework/runner"
	"github.com/plantonhq/planton/pkg/catalogbundle"
	"github.com/plantonhq/planton/pkg/e2e/profile"
	"github.com/plantonhq/planton/pkg/protobufyaml"
	proofv1 "github.com/plantonhq/planton/qa/catalogkindproofrecord/v1"
	"github.com/plantonhq/planton/shared"
)

// backfillUpdateActs records, on every committed OpenTofu proof of the
// provider that predates update acts, whether its run updated the kind: a
// proving scenario carrying a second act that must pass makes it updated
// (what the update did was not observed then), none otherwise. The
// scenarios are read as they stood when the run began, never as they stand
// today. Only update_act is written; a proof with uncommitted edits is left
// alone and listed.
func backfillUpdateActs(root, provider string) error {
	proofs, err := filepath.Glob(filepath.Join(root, "catalog", provider, "*", "e2e", "proof.yaml"))
	if err != nil {
		return err
	}
	counts := map[proofv1.EngineProof_UpdateAct]int{}
	var skipped int
	for _, path := range proofs {
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		kind := filepath.Base(filepath.Dir(filepath.Dir(path)))
		if dirty, _ := gitOutput(root, "status", "--porcelain", "--", filepath.Dir(rel)); strings.TrimSpace(dirty) != "" {
			fmt.Printf("  skipped %s: its folder has uncommitted edits; commit them, then backfill\n", rel)
			skipped++
			continue
		}
		record, err := profile.LoadKindProof(root, provider, kind)
		if err != nil {
			return err
		}
		changed := false
		for _, engine := range record.GetSpec().GetEngines() {
			if engine.GetEngine() != shared.IacProvisioner_tofu || engine.GetUpdateAct() != proofv1.EngineProof_update_act_unspecified {
				continue
			}
			commit := runCommit(root, rel, engine.GetSource(), 0)
			engine.UpdateAct = proofv1.EngineProof_none
			for _, scenario := range engine.GetScenarios() {
				if scenarioRanUpdateAct(root, commit, provider, kind, scenario) {
					engine.UpdateAct = proofv1.EngineProof_updated
					break
				}
			}
			counts[engine.GetUpdateAct()]++
			changed = true
		}
		if !changed {
			continue
		}
		if err := profile.WriteKindProof(root, provider, kind, record.GetSpec()); err != nil {
			return err
		}
	}
	fmt.Printf("backfilled %s: %d updated, %d none (%d skipped)\n", provider, counts[proofv1.EngineProof_updated], counts[proofv1.EngineProof_none], skipped)
	return nil
}

var (
	proveRunSource   = regexp.MustCompile(`^e2e-prove run on (\S+)`)
	reattestedSource = regexp.MustCompile(`since ([0-9a-f]{7,40})`)
)

// runCommit is the commit a proof's run started from: the last commit before
// the run's time. A re-attested proof is followed back to the proof it
// re-attested, at the commit it names. An empty answer reads today's tree.
func runCommit(root, rel, source string, depth int) string {
	if m := proveRunSource.FindStringSubmatch(source); m != nil {
		at, err := time.Parse(time.RFC3339, m[1])
		if err != nil {
			return ""
		}
		commit, _ := gitOutput(root, "rev-list", "-1", "--before="+at.Format(time.RFC3339), "HEAD")
		return strings.TrimSpace(commit)
	}
	if m := reattestedSource.FindStringSubmatch(source); m != nil && depth < 5 {
		earlier, err := gitOutput(root, "show", m[1]+":"+rel)
		if err != nil {
			return ""
		}
		record := &proofv1.CatalogKindProofRecord{}
		if protobufyaml.LoadYamlBytes([]byte(earlier), record) != nil {
			return ""
		}
		for _, engine := range record.GetSpec().GetEngines() {
			if engine.GetEngine() == shared.IacProvisioner_tofu {
				return runCommit(root, rel, engine.GetSource(), depth+1)
			}
		}
	}
	return ""
}

// scenarioRanUpdateAct reads one proving scenario at the commit (today's
// tree when the commit is unknown) and says whether it carries a second act
// that must pass.
func scenarioRanUpdateAct(root, commit, provider, kind, scenario string) bool {
	rel := filepath.ToSlash(filepath.Join("catalog", provider, kind, "e2e", "scenarios", scenario+".yaml"))
	if commit == "" {
		return runner.ScenarioRunsUpdateAct(filepath.Join(root, rel))
	}
	content, err := gitOutput(root, "show", commit+":"+rel)
	if err != nil {
		return false
	}
	file, err := os.CreateTemp("", "e2eprove-scenario-*.yaml")
	if err != nil {
		return false
	}
	defer os.Remove(file.Name())
	if _, err := file.WriteString(content); err != nil {
		file.Close()
		return false
	}
	file.Close()
	return runner.ScenarioRunsUpdateAct(file.Name())
}

// stateKeptClause is what the import round-trip once appended to its errors,
// naming where the run kept the deployed state on its own machine.
var stateKeptClause = regexp.MustCompile(`;?\s*deployed state kept at \S+`)

// scrubImportReasons removes the path of the proving machine from every
// committed proof's import reason. Only the reason changes; every date and
// digest stays. A reason that still names a machine path after the scrub is
// listed for a new run.
func scrubImportReasons(root, provider string) error {
	proofs, err := filepath.Glob(filepath.Join(root, "catalog", provider, "*", "e2e", "proof.yaml"))
	if err != nil {
		return err
	}
	var scrubbed int
	for _, path := range proofs {
		kind := filepath.Base(filepath.Dir(filepath.Dir(path)))
		record, err := profile.LoadKindProof(root, provider, kind)
		if err != nil {
			return err
		}
		changed := false
		for _, engine := range record.GetSpec().GetEngines() {
			result := engine.GetImport()
			if result == nil {
				continue
			}
			if clean := stateKeptClause.ReplaceAllString(result.GetReason(), ""); clean != result.GetReason() {
				result.Reason = clean
				changed = true
			}
			if leak := catalogbundle.MachinePath(result.GetReason()); leak != "" {
				fmt.Printf("  %s: its import reason still names %s; run the kind again\n", kind, leak)
			}
		}
		if !changed {
			continue
		}
		if err := profile.WriteKindProof(root, provider, kind, record.GetSpec()); err != nil {
			return err
		}
		scrubbed++
	}
	fmt.Printf("scrubbed %d %s import reasons\n", scrubbed, provider)
	return nil
}
