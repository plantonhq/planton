package runner

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/plantonhq/planton/pkg/catalogbundle"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/plantonhq/planton/e2e/framework/provider"
	"github.com/plantonhq/planton/pkg/downloads/modulefiles"
	"github.com/plantonhq/planton/pkg/failure"
)

// Prove mode runs a kind's existing lanes to PROVE its permission manifest:
// every scenario deploys, updates, imports by adoption and destroys as an
// identity holding exactly the manifest's groups the scenario turns on, on
// OpenTofu. The prover (tools/e2eprove, `make e2e-prove`) turns it on, reads
// the result file each lane writes, and records a proof for every kind whose
// lanes all passed. It changes no scenario file: an empty identity
// annotation is read as "declared".
const (
	// ProveEnvVar turns prove mode on ("1").
	ProveEnvVar = "PLANTON_E2E_PROVE"
	// ProveResultsDirEnvVar is the directory each lane writes its result
	// file into, <kind>.<scenario>.json.
	ProveResultsDirEnvVar = "PLANTON_E2E_PROVE_RESULTS"
)

// ProveMode reports whether the lanes run to prove their manifests.
func ProveMode() bool {
	return os.Getenv(ProveEnvVar) == "1"
}

// ProveResult is one lane's account of what it proved, read by the prover.
type ProveResult struct {
	Kind     string `json:"kind"`
	Provider string `json:"provider"`
	Scenario string `json:"scenario"`
	Engine   string `json:"engine"`
	// Excluded says why the scenario cannot prove the manifest sufficient
	// (it expects a failure, or deploys as some other identity); such a
	// lane does not run and counts neither way.
	Excluded string `json:"excluded,omitempty"`
	Passed   bool   `json:"passed"`
	// FailedPhase and Error describe the first failure.
	FailedPhase string `json:"failedPhase,omitempty"`
	Error       string `json:"error,omitempty"`
	// RefusedPermission and RefusalKind name what the cloud refused, when
	// the failure was a refusal.
	RefusedPermission string `json:"refusedPermission,omitempty"`
	RefusalKind       string `json:"refusalKind,omitempty"`
	// Granted are the manifest groups the lane's identity held.
	Granted []ProveGrantedGroup `json:"granted,omitempty"`
	// Import is the adoption round-trip's result.
	Import ProveImportResult `json:"import"`
	// ModuleDigest is the kind's OpenTofu module digest when the lane
	// started: the bytes it deployed. The prover writes no proof for a kind
	// whose module moved under the run (another session's edit), because the
	// proof would name bytes no lane ran.
	ModuleDigest string `json:"moduleDigest,omitempty"`
	// UpdateAct is what the lane's second act did, read from the engine's
	// plan (UpdateActInPlace, UpdateActReplaced, UpdateActUpdated), or
	// UpdateActNone when the scenario has no second act. Empty in a result
	// written before acts were recorded: unknown, never none.
	UpdateAct string `json:"updateAct,omitempty"`
	// RecipeDigest is the kind's import recipe digest when the lane
	// started: the recipe its import round-trip tested. A proof never
	// credits an import to a recipe that changed after.
	RecipeDigest string `json:"recipeDigest,omitempty"`
}

// ProveGrantedGroup is one group a lane's identity held, and where.
type ProveGrantedGroup struct {
	Key         string   `json:"key"`
	Reach       string   `json:"reach"`
	Permissions []string `json:"permissions"`
}

// ProveImportResult is the adoption round-trip's outcome on a lane.
type ProveImportResult struct {
	// Result is round_tripped, failed, skipped or not_attempted.
	Result     string   `json:"result"`
	Reason     string   `json:"reason,omitempty"`
	Attributes []string `json:"attributes,omitempty"`
}

// proveExclusion says why a scenario cannot prove its kind's manifest
// sufficient, or "" when it can.
func proveExclusion(tc *provider.KindTestContext) string {
	if tc.Engine != "terraform" {
		return "prove mode runs the OpenTofu lanes only"
	}
	if v, _ := ManifestAnnotation(tc.ManifestPath, ExpectDeployFailureAnnotation); v != "" {
		return "the scenario expects its deploy to fail"
	}
	if v, _ := ManifestAnnotation(tc.ManifestPath, ExpectUpgradeFailureAnnotation); v != "" {
		return "the scenario expects its upgrade to fail"
	}
	if v, _ := ManifestAnnotation(tc.ManifestPath, IdentityAnnotation); v != "" && v != "declared" {
		return "the scenario deploys as " + v + ", not exactly the manifest"
	}
	return ""
}

// proveIdentitySpec is the identity a lane deploys as in prove mode: the
// scenario's own annotation, or the declared identity when it names none.
func proveIdentitySpec(spec string) string {
	if spec == "" && ProveMode() {
		return "declared"
	}
	return spec
}

// proveRecorder collects one lane's result as the lane runs.
type proveRecorder struct {
	result ProveResult
}

func newProveRecorder(tc *provider.KindTestContext, scenarioManifest string) *proveRecorder {
	r := &proveRecorder{result: ProveResult{
		Kind:     tc.Kind,
		Provider: tc.Provider,
		Scenario: ScenarioSlug(scenarioManifest),
		Engine:   tc.Engine,
		Import:   ProveImportResult{Result: "not_attempted"},
		// A second act that passes replaces this (recordUpdate).
		UpdateAct: UpdateActNone,
	}}
	if ProveMode() {
		// A digest that cannot be read leaves the field empty, which the
		// prover reads as "unknown" and refuses to prove on.
		r.result.ModuleDigest, _ = modulefiles.TerraformDigest(modulefiles.WorkingTree(tc.RepoRoot), ModuleDirOf(tc.Provider, tc.Kind))
		r.result.RecipeDigest, _ = catalogbundle.ImportRecipeDigestFrom(modulefiles.WorkingTree(tc.RepoRoot), tc.Provider, tc.Kind)
	}
	return r
}

// ModuleDirOf is a kind's OpenTofu module folder, relative to the repository
// root: the folder a proof's module digest is computed over.
func ModuleDirOf(provider, kind string) string {
	return "catalog/" + provider + "/" + kind + "/iac/tf"
}

// recordGrant notes the groups the lane's identity holds.
func (r *proveRecorder) recordGrant(ctx context.Context, tc *provider.KindTestContext) {
	groups, err := provider.DeclaredGroups(ctx, tc)
	if err != nil {
		return
	}
	for _, g := range groups {
		r.result.Granted = append(r.result.Granted, ProveGrantedGroup{Key: g.Key, Reach: g.Reach.String(), Permissions: g.Permissions})
	}
}

// recordUpdate notes what the lane's passing second act did.
func (r *proveRecorder) recordUpdate(act string) {
	r.result.UpdateAct = act
}

// recordFailure notes the lane's first failure and, when the cloud refused a
// permission, which one.
func (r *proveRecorder) recordFailure(tc *provider.KindTestContext, harness provider.Harness, phase Phase, err error) {
	if r.result.FailedPhase != "" {
		return
	}
	r.result.FailedPhase = string(phase)
	r.result.Error = lastLines(err.Error(), 12)
	var explained *failure.Failure
	if errors.As(err, &explained) && explained.Refusal != nil {
		r.result.RefusedPermission = explained.Refusal.Permission
		r.result.RefusalKind = string(explained.Refusal.Kind)
		return
	}
	for _, f := range failure.Explain(err.Error()) {
		if f.Refusal != nil {
			r.result.RefusedPermission = f.Refusal.Permission
			r.result.RefusalKind = string(f.Refusal.Kind)
			return
		}
	}
	if judge, ok := harness.(provider.GrantPropagationJudge); ok {
		if permission, _ := judge.HeldPermissionRefused(tc, err); permission != "" {
			r.result.RefusedPermission = permission
			r.result.RefusalKind = string(failure.RefusalPlain)
		}
	}
}

// write saves the lane's result where the prover reads it; a lane outside
// prove mode, or with no results directory, writes nothing.
func (r *proveRecorder) write(passed bool) {
	dir := os.Getenv(ProveResultsDirEnvVar)
	if !ProveMode() || dir == "" {
		return
	}
	r.result.Passed = passed && r.result.Excluded == ""
	content, err := json.MarshalIndent(r.result, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, r.result.Kind+"."+r.result.Scenario+".json"), content, 0o644)
}

var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

// errorReason is the part of an engine's error a reader needs: its first
// "Error:" line and the lines after it, without terminal colours. OpenTofu
// draws its diagnostics in a box whose last lines are only the border.
func errorReason(text string, n int) string {
	lines := strings.Split(strings.TrimSpace(ansiEscape.ReplaceAllString(text, "")), "\n")
	for i, line := range lines {
		if strings.Contains(line, "Error:") {
			end := i + n
			if end > len(lines) {
				end = len(lines)
			}
			var kept []string
			for _, l := range lines[i:end] {
				if l = strings.TrimSpace(strings.Trim(l, "│╷╵ ")); l != "" {
					kept = append(kept, l)
				}
			}
			return strings.Join(kept, "\n")
		}
	}
	return lastLines(ansiEscape.ReplaceAllString(text, ""), n)
}

func lastLines(text string, n int) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// importNotRun says why a lane in prove mode did not attempt the adoption
// round-trip.
func importNotRun(tc *provider.KindTestContext) ProveImportResult {
	if reason, _ := ManifestAnnotation(tc.ManifestPath, ImportRoundTripSkipAnnotation); reason != "" {
		return ProveImportResult{Result: "skipped", Reason: reason}
	}
	return ProveImportResult{Result: "not_attempted", Reason: "The kind has no import recipe yet."}
}

// bindAsHarness rebinds the lane to the harness's own credentials, so what
// follows (the cleanup destroy) runs with the rights the declared identity
// may lack.
func bindAsHarness(tc *provider.KindTestContext, manifestPath string) error {
	if tc.IdentityProviderConfig == "" {
		return nil
	}
	tc.IdentityProviderConfig = ""
	return bindManifest(tc, manifestPath)
}
