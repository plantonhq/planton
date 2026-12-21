package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"sigs.k8s.io/yaml"

	"github.com/plantonhq/planton/e2e/framework/runner"
	permissionsv1 "github.com/plantonhq/planton/iac/catalogkindpermissions/v1"
	"github.com/plantonhq/planton/pkg/catalogbundle"
	"github.com/plantonhq/planton/pkg/downloads/modulefiles"
	"github.com/plantonhq/planton/pkg/e2e/profile"
	"github.com/plantonhq/planton/pkg/iac/permissions"
	"github.com/plantonhq/planton/pkg/iac/permissions/provenancewrite"
	kindv1 "github.com/plantonhq/planton/qa/catalogkinde2eprofile/v1"
	proofv1 "github.com/plantonhq/planton/qa/catalogkindproofrecord/v1"
	"github.com/plantonhq/planton/shared"
)

func readResults(dir string) ([]runner.ProveResult, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var results []runner.ProveResult
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var r runner.ProveResult
		if err := json.Unmarshal(raw, &r); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		results = append(results, r)
	}
	return results, nil
}

// verdict sorts one kind's lane results: proven when at least one scenario
// proved and none failed; refused when a cloud refused a permission;
// broken otherwise.
type kindOutcome struct {
	kind     string
	proved   []runner.ProveResult
	failures []runner.ProveResult
	// excluded is the first excluded scenario's reason, said when no
	// scenario of the kind could prove it.
	excluded string
}

func outcomes(results []runner.ProveResult) []*kindOutcome {
	byKind := map[string]*kindOutcome{}
	for _, r := range results {
		o := byKind[r.Kind]
		if o == nil {
			o = &kindOutcome{kind: r.Kind}
			byKind[r.Kind] = o
		}
		switch {
		case r.Excluded != "":
			if o.excluded == "" {
				o.excluded = r.Excluded
			}
		case r.Passed:
			o.proved = append(o.proved, r)
		default:
			o.failures = append(o.failures, r)
		}
	}
	var out []*kindOutcome
	for _, o := range byKind {
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].kind < out[j].kind })
	return out
}

type queueEntry struct {
	Kind       string `json:"kind"`
	Scenario   string `json:"scenario"`
	Phase      string `json:"phase"`
	Permission string `json:"permission,omitempty"`
	Refusal    string `json:"refusal,omitempty"`
	Error      string `json:"error,omitempty"`
}

// skippedEntry is a kind the run did not prove, and why: every kind of the
// provider lands in exactly one of the proven list, refused.yaml, broken.yaml
// or skipped.yaml.
type skippedEntry struct {
	Kind   string `json:"kind"`
	Reason string `json:"reason"`
}

// runAccount is what a finished run hands the recorder.
type runAccount struct {
	root, provider, runDir string
	results                []runner.ProveResult
	// kinds is every kind the run was asked to prove.
	kinds []string
	// skipped are the kinds the run never started, with the reason.
	skipped []skippedEntry
	noted   []string
}

// record writes every proven kind's proof and flags, and the run's refused,
// broken and skipped queues, and returns the closing summary. A kind whose
// record cannot be written is listed with the reason; the queues are written
// whatever happens to any one kind.
func record(a runAccount) (string, error) {
	var refused, broken []queueEntry
	var proven, pendingProven []string
	skipped := append([]skippedEntry{}, a.skipped...)
	seen := map[string]bool{}
	for _, s := range skipped {
		seen[s.Kind] = true
	}
	for _, o := range outcomes(a.results) {
		seen[o.kind] = true
		if len(o.failures) == 0 && len(o.proved) == 0 {
			skipped = append(skipped, skippedEntry{Kind: o.kind, Reason: "every scenario is excluded from proving: " + o.excluded})
			continue
		}
		if len(o.failures) == 0 {
			if reason := writeProof(a.root, a.provider, o.kind, o.proved); reason != "" {
				skipped = append(skipped, skippedEntry{Kind: o.kind, Reason: reason})
				continue
			}
			proven = append(proven, o.kind)
			if pendingProof(a.root, a.provider, o.kind) {
				pendingProven = append(pendingProven, o.kind)
			}
			continue
		}
		for _, f := range o.failures {
			entry := queueEntry{Kind: f.Kind, Scenario: f.Scenario, Phase: f.FailedPhase, Permission: f.RefusedPermission, Refusal: f.RefusalKind, Error: f.Error}
			if f.RefusalKind != "" {
				entry.Error = ""
				refused = append(refused, entry)
			} else {
				broken = append(broken, entry)
			}
		}
	}
	for _, kind := range a.kinds {
		if !seen[kind] {
			skipped = append(skipped, skippedEntry{Kind: kind, Reason: "no OpenTofu lane wrote a result; lanes.jsonl says why (a missing module, a skipped scenario, or a test that never started)"})
		}
	}
	sort.Slice(skipped, func(i, j int) bool { return skipped[i].Kind < skipped[j].Kind })
	files := map[string]interface{}{"refused.yaml": refused, "broken.yaml": broken, "skipped.yaml": skipped}
	for name, entries := range files {
		body, err := yaml.Marshal(entries)
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(a.runDir, name), body, 0o644); err != nil {
			return "", err
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\nproven (%d): %s\n", len(proven), strings.Join(proven, ", "))
	if len(pendingProven) > 0 {
		fmt.Fprintf(&b, "proven on OpenTofu while their profile still reads pending_proof (Pulumi not run); settle each profile by hand: %s\n", strings.Join(pendingProven, ", "))
	}
	fmt.Fprintf(&b, "refused, with the permission each cloud named: %s (%d)\n", filepath.Join(a.runDir, "refused.yaml"), len(refused))
	fmt.Fprintf(&b, "broken for another reason: %s (%d)\n", filepath.Join(a.runDir, "broken.yaml"), len(broken))
	fmt.Fprintf(&b, "not proven by this run, each with its reason: %s (%d)\n", filepath.Join(a.runDir, "skipped.yaml"), len(skipped))
	if len(a.noted) > 0 {
		fmt.Fprintf(&b, "uncommitted files the lanes neither compile nor deploy (noted): %s\n", strings.Join(a.noted, ", "))
	}
	b.WriteString("proof records and permission flags are written, not committed: review the diff, then commit it.\n")
	return b.String(), nil
}

// pendingProof reports whether the kind's profile still awaits its first live
// proof.
func pendingProof(root, provider, kind string) bool {
	p, err := profile.LoadKindProfile(root, provider, kind)
	return err == nil && p.GetSpec().GetStatus() == kindv1.CatalogKindE2EProfileSpec_pending_proof
}

// writeProof writes the kind's OpenTofu proof (keeping any other engine's)
// and marks the groups its scenarios held proven. It returns why it wrote
// nothing, or "" once it wrote: a proof names the module digest its lanes
// started on, so a module that moved during the run (another session's
// commit) gets no proof.
func writeProof(root, provider, kind string, proved []runner.ProveResult) string {
	digest, err := modulefiles.TerraformDigest(modulefiles.WorkingTree(root), runner.ModuleDirOf(provider, kind))
	if err != nil {
		return "its module digest could not be read: " + err.Error()
	}
	for _, r := range proved {
		if r.ModuleDigest != digest {
			return "its OpenTofu module changed while the run was proving it; run it again"
		}
	}
	if err := writeProofAt(root, provider, kind, digest, proved); err != nil {
		return "its proof could not be recorded: " + err.Error()
	}
	return ""
}

func writeProofAt(root, provider, kind, digest string, proved []runner.ProveResult) error {
	recipe, err := catalogbundle.ImportRecipeDigest(filepath.Join(root, "catalog"), provider, kind)
	if err != nil {
		return err
	}
	manifest, err := permissions.Load(root, provider, kind)
	if err != nil {
		return err
	}
	engine := &proofv1.EngineProof{
		Engine:       shared.IacProvisioner_tofu,
		ModuleDigest: digest,
		ProvenOn:     time.Now().UTC().Format("2006-01-02"),
		Source:       "e2e-prove run on " + time.Now().UTC().Format(time.RFC3339),
		Import:       importProof(proved, recipe),
	}
	held := map[string]bool{}
	perms := map[string]bool{}
	for _, r := range proved {
		engine.Scenarios = append(engine.Scenarios, r.Scenario)
		for _, g := range r.Granted {
			if !held[g.Key] {
				held[g.Key] = true
				engine.Granted = append(engine.Granted, &proofv1.GrantedGroup{Key: g.Key, Reach: reachOf(g.Reach)})
			}
			for _, p := range g.Permissions {
				perms[p] = true
			}
		}
	}
	for p := range perms {
		engine.GrantedPermissions = append(engine.GrantedPermissions, p)
	}
	sort.Strings(engine.Scenarios)
	sort.Strings(engine.GrantedPermissions)

	spec := &proofv1.CatalogKindProofRecordSpec{Engines: []*proofv1.EngineProof{engine}}
	if existing, err := profile.LoadKindProof(root, provider, kind); err == nil && existing != nil {
		for _, other := range existing.GetSpec().GetEngines() {
			if other.GetEngine() == shared.IacProvisioner_pulumi {
				spec.Engines = append(spec.Engines, other)
				for _, g := range other.GetGranted() {
					held[g.GetKey()] = true
				}
			}
		}
	}
	if err := profile.WriteKindProof(root, provider, kind, spec); err != nil {
		return err
	}
	return markProven(root, provider, kind, manifest, held)
}

func importProof(proved []runner.ProveResult, recipe string) *proofv1.ImportProof {
	result := &proofv1.ImportProof{Result: proofv1.ImportResult_not_attempted, RecipeDigest: recipe}
	for _, r := range proved {
		switch r.Import.Result {
		case "failed":
			return &proofv1.ImportProof{Result: proofv1.ImportResult_failed, Reason: r.Import.Reason, RecipeDigest: recipe}
		case "round_tripped":
			result.Result = proofv1.ImportResult_round_tripped
			result.AttributesSupplied = append(result.AttributesSupplied, r.Import.Attributes...)
		case "skipped":
			if result.Result == proofv1.ImportResult_not_attempted {
				result.Result, result.Reason = proofv1.ImportResult_skipped, r.Import.Reason
			}
		default:
			if result.Reason == "" {
				result.Reason = r.Import.Reason
			}
		}
	}
	return result
}

// markProven sets each group's flag to what the kind's proofs now show:
// proven when some engine's proof held it, derived otherwise. A group an
// earlier run held but this one did not (a module change, a scenario
// change) goes back to derived, so a flag never outlives its proof.
func markProven(root, provider, kind string, manifest *permissionsv1.CatalogKindPermissions, held map[string]bool) error {
	path := permissions.Path(root, provider, kind)
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	changes := map[string]string{}
	for _, g := range permissions.Groups(manifest) {
		proven := g.Provenance == permissionsv1.Provenance_proven
		switch {
		case held[g.Key] && !proven:
			changes[g.Key] = "proven"
		case !held[g.Key] && proven:
			changes[g.Key] = "derived"
		}
	}
	if len(changes) == 0 {
		return nil
	}
	updated, err := provenancewrite.Set(raw, changes)
	if err != nil {
		return err
	}
	return os.WriteFile(path, updated, 0o644)
}

func reachOf(name string) permissionsv1.PermissionReach {
	if v, ok := permissionsv1.PermissionReach_value[name]; ok {
		return permissionsv1.PermissionReach(v)
	}
	return permissionsv1.PermissionReach_target
}
