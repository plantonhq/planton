package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"sigs.k8s.io/yaml"

	"github.com/plantonhq/planton/e2e/framework/discovery"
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

// kindOutcome sorts one kind's lane results: proven when at least one
// scenario proved, none failed and none was left unfinished; refused when a
// cloud refused a permission; broken otherwise.
type kindOutcome struct {
	kind     string
	proved   []runner.ProveResult
	failures []runner.ProveResult
	// excluded is the first excluded scenario's reason, said when no
	// scenario of the kind could prove it.
	excluded string
	// ran is every scenario that wrote a result, excluded ones included.
	ran map[string]bool
}

func outcomes(results []runner.ProveResult) []*kindOutcome {
	byKind := map[string]*kindOutcome{}
	for _, r := range results {
		o := byKind[r.Kind]
		if o == nil {
			o = &kindOutcome{kind: r.Kind, ran: map[string]bool{}}
			byKind[r.Kind] = o
		}
		o.ran[r.Scenario] = true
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

// owedScenario is a scenario a kind's OpenTofu lane runs in prove mode;
// skip, when set, is why the lane leaves it out on purpose.
type owedScenario struct {
	name, skip string
}

// owedScenarios lists the kind's scenarios the way its lane discovers them,
// marking the ones the lane skips by the runner's own rules: a scenario that
// does not run on OpenTofu, or one whose required environment is unset.
func owedScenarios(root, provider, kind string) ([]owedScenario, error) {
	scenarios, err := discovery.DiscoverTestScenarios(root, provider, kind)
	if err != nil {
		return nil, err
	}
	var owed []owedScenario
	for _, s := range scenarios {
		o := owedScenario{name: s.Name}
		if ok, err := runner.ScenarioSupportsEngine(s.ManifestPath, "terraform"); err == nil && !ok {
			o.skip = "the scenario does not run on OpenTofu (per " + runner.ScenarioEnginesAnnotation + ")"
		} else if missing, err := runner.ScenarioMissingRequiredEnv(s.ManifestPath); err == nil && len(missing) > 0 {
			o.skip = "needs environment variables that are unset: " + strings.Join(missing, ", ") + " (per " + runner.ScenarioRequiredEnvAnnotation + ")"
		}
		owed = append(owed, o)
	}
	return owed, nil
}

// laneAccount is what go test's JSON stream says about each kind's scenario
// subtests: which started, and which the lane skipped and why.
type laneAccount struct {
	started map[string]map[string]bool
	skipped map[string]map[string]string
	// startedAt is the first event's time: when the run began. A proof
	// recorded from the run, now or again later, carries this date.
	startedAt time.Time
}

// readLaneAccount reads the run's lanes.jsonl; a missing file is an empty
// account.
func readLaneAccount(path string) laneAccount {
	f, err := os.Open(path)
	if err != nil {
		return laneAccount{}
	}
	defer f.Close()
	return parseLaneAccount(f)
}

var goFileLinePrefix = regexp.MustCompile(`^\S+\.go:\d+: `)

func parseLaneAccount(stream io.Reader) laneAccount {
	account := laneAccount{started: map[string]map[string]bool{}, skipped: map[string]map[string]string{}}
	lastLine := map[string]string{}
	scanner := bufio.NewScanner(stream)
	scanner.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for scanner.Scan() {
		var event struct {
			Time   time.Time
			Action string
			Test   string
			Output string
		}
		if json.Unmarshal(scanner.Bytes(), &event) != nil {
			continue
		}
		if account.startedAt.IsZero() && !event.Time.IsZero() {
			account.startedAt = event.Time.UTC()
		}
		top, rest, ok := strings.Cut(event.Test, "/")
		if !ok {
			continue
		}
		kind := laneKind(top)
		scenario, _, _ := strings.Cut(rest, "/")
		key := kind + "/" + scenario
		switch event.Action {
		case "run":
			if account.started[kind] == nil {
				account.started[kind] = map[string]bool{}
			}
			account.started[kind][scenario] = true
		case "output":
			line := strings.TrimSpace(event.Output)
			if line != "" && !strings.HasPrefix(line, "=== ") && !strings.HasPrefix(line, "--- ") {
				lastLine[key] = goFileLinePrefix.ReplaceAllString(line, "")
			}
		case "skip":
			if account.skipped[kind] == nil {
				account.skipped[kind] = map[string]string{}
			}
			reason := lastLine[key]
			if reason == "" {
				reason = "the lane skipped it"
			}
			account.skipped[kind][scenario] = reason
		}
	}
	return account
}

// laneKind is the kind folder a lane's test name spells in Go's case:
// TestKubernetesCertManager_Terraform is kubernetescertmanager.
func laneKind(test string) string {
	name := strings.ToLower(strings.TrimPrefix(test, "Test"))
	for _, suffix := range []string{"_terraform", "_tofu"} {
		name = strings.TrimSuffix(name, suffix)
	}
	return name
}

// reconcile holds what the kind's lane owed against what it wrote. A scenario
// with no result is unfinished unless the runner's own rules, or the lane
// itself, skipped it; a skipped one is listed with its reason.
func reconcile(o *kindOutcome, owed []owedScenario, lanes laneAccount) (unfinished []string, skips []skippedEntry) {
	dropUnowed(o, owed)
	for _, s := range owed {
		if o.ran[s.name] {
			continue
		}
		reason := s.skip
		if reason == "" {
			reason = lanes.skipped[o.kind][s.name]
		}
		if reason != "" {
			skips = append(skips, skippedEntry{Kind: o.kind, Scenario: s.name, Reason: reason})
			continue
		}
		unfinished = append(unfinished, s.name)
	}
	return unfinished, skips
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
// or skipped.yaml. An entry naming a scenario is one scenario a lane skipped
// on purpose; its kind is judged by the scenarios that ran.
type skippedEntry struct {
	Kind     string `json:"kind"`
	Scenario string `json:"scenario,omitempty"`
	Reason   string `json:"reason"`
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
	lanes := readLaneAccount(filepath.Join(a.runDir, "lanes.jsonl"))
	ranAt := lanes.startedAt
	if ranAt.IsZero() {
		ranAt = time.Now().UTC()
	}
	all := outcomes(a.results)
	// A kind whose lane started a scenario but wrote no result at all is
	// still held to what it owed.
	for _, kind := range a.kinds {
		if seen[kind] || len(lanes.started[kind]) == 0 || hasOutcome(all, kind) {
			continue
		}
		all = append(all, &kindOutcome{kind: kind, ran: map[string]bool{}})
	}
	for _, o := range all {
		owed, err := owedScenarios(a.root, a.provider, o.kind)
		if err != nil {
			seen[o.kind] = true
			broken = append(broken, queueEntry{Kind: o.kind, Error: "its scenarios could not be listed, so the run cannot tell they all finished: " + err.Error()})
			refused, broken = queueFailures(o, refused, broken)
			continue
		}
		unfinished, skips := reconcile(o, owed, lanes)
		skipped = append(skipped, skips...)
		if len(unfinished) > 0 {
			seen[o.kind] = true
			for _, name := range unfinished {
				broken = append(broken, queueEntry{Kind: o.kind, Scenario: name, Error: "scenario " + name + " did not finish (timeout or interrupted run)"})
			}
			refused, broken = queueFailures(o, refused, broken)
			continue
		}
		if len(o.ran) == 0 {
			continue
		}
		seen[o.kind] = true
		if len(o.failures) == 0 && len(o.proved) == 0 {
			skipped = append(skipped, skippedEntry{Kind: o.kind, Reason: "every scenario is excluded from proving: " + o.excluded})
			continue
		}
		if len(o.failures) == 0 {
			if reason := writeProof(a.root, a.provider, o.kind, o.proved, ranAt); reason != "" {
				skipped = append(skipped, skippedEntry{Kind: o.kind, Reason: reason})
				continue
			}
			proven = append(proven, o.kind)
			if pendingProof(a.root, a.provider, o.kind) {
				pendingProven = append(pendingProven, o.kind)
			}
			continue
		}
		refused, broken = queueFailures(o, refused, broken)
	}
	for _, kind := range a.kinds {
		if !seen[kind] {
			skipped = append(skipped, skippedEntry{Kind: kind, Reason: "no OpenTofu lane wrote a result; lanes.jsonl says why (a missing module, a skipped scenario, or a test that never started)"})
		}
	}
	sort.SliceStable(skipped, func(i, j int) bool {
		if skipped[i].Kind != skipped[j].Kind {
			return skipped[i].Kind < skipped[j].Kind
		}
		return skipped[i].Scenario < skipped[j].Scenario
	})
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

// queueFailures adds the kind's failed scenarios to the refused or broken
// queue.
func queueFailures(o *kindOutcome, refused, broken []queueEntry) ([]queueEntry, []queueEntry) {
	for _, f := range o.failures {
		entry := queueEntry{Kind: f.Kind, Scenario: f.Scenario, Phase: f.FailedPhase, Permission: f.RefusedPermission, Refusal: f.RefusalKind, Error: f.Error}
		if f.RefusalKind != "" {
			entry.Error = ""
			refused = append(refused, entry)
		} else {
			broken = append(broken, entry)
		}
	}
	return refused, broken
}

func hasOutcome(list []*kindOutcome, kind string) bool {
	for _, o := range list {
		if o.kind == kind {
			return true
		}
	}
	return false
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
func writeProof(root, provider, kind string, proved []runner.ProveResult, ranAt time.Time) string {
	digest, err := modulefiles.TerraformDigest(modulefiles.WorkingTree(root), runner.ModuleDirOf(provider, kind))
	if err != nil {
		return "its module digest could not be read: " + err.Error()
	}
	for _, r := range proved {
		if r.ModuleDigest != digest {
			return "its OpenTofu module changed while the run was proving it; run it again"
		}
	}
	if err := writeProofAt(root, provider, kind, digest, proved, ranAt); err != nil {
		return "its proof could not be recorded: " + err.Error()
	}
	return ""
}

// writeProofAt writes the kind's proof as of ranAt, the run's start: a run
// recorded again later keeps the day it ran.
func writeProofAt(root, provider, kind, digest string, proved []runner.ProveResult, ranAt time.Time) error {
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
		ProvenOn:     ranAt.Format("2006-01-02"),
		Source:       "e2e-prove run on " + ranAt.Format(time.RFC3339),
		Import:       importProof(proved, recipe),
		UpdateAct:    provedUpdateAct(root, provider, kind, proved),
	}
	if path := catalogbundle.MachinePath(engine.GetImport().GetReason()); path != "" {
		return fmt.Errorf("its import reason names %s, a path on this machine; a proof's reason is public, so the run's message must not carry it", path)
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
		if r.RecipeDigest != "" && r.RecipeDigest != recipe {
			// The round-trip tested a recipe that has changed since: it
			// proves nothing about the recipe the proof would name.
			return &proofv1.ImportProof{Result: proofv1.ImportResult_not_attempted, RecipeDigest: recipe,
				Reason: "The import recipe changed after the run that tested it; it needs a new run."}
		}
	}
	for _, r := range proved {
		switch r.Import.Result {
		case "failed":
			return &proofv1.ImportProof{Result: proofv1.ImportResult_failed, Reason: r.Import.Reason, RecipeDigest: recipe}
		case "round_tripped":
			result.Result = proofv1.ImportResult_round_tripped
			for _, attribute := range r.Import.Attributes {
				if !slices.Contains(result.AttributesSupplied, attribute) {
					result.AttributesSupplied = append(result.AttributesSupplied, attribute)
				}
			}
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

// dropUnowed sets aside the results of scenarios the runner's own rules say
// an OpenTofu lane does not run: a lane built before it honoured those rules
// may have run one anyway, and its result says nothing the kind owes.
func dropUnowed(o *kindOutcome, owed []owedScenario) {
	skip := map[string]bool{}
	for _, s := range owed {
		if s.skip != "" {
			skip[s.name] = true
		}
	}
	keep := func(results []runner.ProveResult) []runner.ProveResult {
		var kept []runner.ProveResult
		for _, r := range results {
			if !skip[r.Scenario] {
				kept = append(kept, r)
			}
		}
		return kept
	}
	o.proved, o.failures = keep(o.proved), keep(o.failures)
	for name := range skip {
		delete(o.ran, name)
	}
}

// provedUpdateAct is the strongest update act across the proving scenarios'
// lanes. A lane result written before acts were recorded says nothing; the
// scenario's own manifest then decides whether an update act ran, never how.
func provedUpdateAct(root, provider, kind string, proved []runner.ProveResult) proofv1.EngineProof_UpdateAct {
	var acts []string
	for _, r := range proved {
		act := r.UpdateAct
		if act == "" {
			act = runner.UpdateActNone
			if runner.ScenarioRunsUpdateAct(filepath.Join(root, "catalog", provider, kind, "e2e", "scenarios", r.Scenario+".yaml")) {
				act = runner.UpdateActUpdated
			}
		}
		acts = append(acts, act)
	}
	return updateActOf(runner.StrongestUpdateAct(acts...))
}

// updateActOf is the proof record's spelling of a lane's update act.
func updateActOf(act string) proofv1.EngineProof_UpdateAct {
	switch act {
	case runner.UpdateActInPlace:
		return proofv1.EngineProof_in_place
	case runner.UpdateActReplaced:
		return proofv1.EngineProof_replaced
	case runner.UpdateActUpdated:
		return proofv1.EngineProof_updated
	case runner.UpdateActNone:
		return proofv1.EngineProof_none
	}
	return proofv1.EngineProof_update_act_unspecified
}
