// Lifecycle lanes: scenarios whose PROOF is what happens to a deployed
// component AFTER its first install. The standard lifecycle deploys once,
// verifies, destroys, and verifies absence; three annotations extend it so a
// scenario can prove the promises a module makes about its second act:
//
//   - upgrade: a second manifest (a changed field, typically a version bump)
//     is deployed against the SAME stack after VERIFY-RES, then the kind's
//     verifier checks the deployed state against the second manifest. This
//     is how "bumping the version re-applies the CRDs" becomes a fact.
//   - expect-upgrade-failure: the second deploy must FAIL, for exactly the
//     class the scenario names (a refused schema downgrade, a version that
//     is not published). The engine's error goes to the harness's
//     DeployFailureVerifier, then the original inputs are restored and the
//     first install is destroyed normally.
//   - reinstall: after DESTROY and VERIFY-CLN, the same manifest is deployed
//     AGAIN, verified, destroyed, and verified absent. This is how "kept
//     resources are re-adopted on reinstall" becomes a fact. Named with a
//     file instead of "true", the reinstall deploys that second act: the
//     install declared anew around what the first one kept, which is how a
//     restore from the first install's backup becomes a fact for software
//     that runs one install per cluster.
//
// All three reuse the engine-specific input binding runValidate performs,
// so a second manifest reaches the engine exactly the way the first did.
//
// A second act may name what the first act made: a ${E2E_FIRST_ACT_OUTPUT:key}
// token expands, right before the second deploy, to the first act's output
// of that key (its flattened form, as VERIFY-OUT read it). This is how an
// upgrade declares a value only the cloud assigns at the first deploy -- a
// Cloudflare Worker's canary keeps serving the version the first act
// uploaded, by its id. A key the first act did not output fails the phase.

package runner

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	tt "github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/e2e/framework/discovery"
	"github.com/plantonhq/planton/e2e/framework/provider"
	"github.com/plantonhq/planton/pkg/failure"
)

const (
	// UpgradeManifestAnnotation names a second manifest, relative to the
	// scenario file, deployed against the same stack after VERIFY-RES. The
	// two manifests must describe the same resource (same metadata.name);
	// only fields change.
	UpgradeManifestAnnotation = "planton.dev/e2e-upgrade-manifest"

	// ExpectUpgradeFailureAnnotation, together with UpgradeManifestAnnotation,
	// declares that the second deploy must FAIL. The value names the failure
	// class the harness's DeployFailureVerifier must pin (e.g.
	// "crd-schema-downgrade").
	ExpectUpgradeFailureAnnotation = "planton.dev/e2e-expect-upgrade-failure"

	// ReinstallAnnotation deploys a second install after the first destroy
	// has been verified, then destroys and verifies again. "true" reinstalls
	// the scenario itself; a file name, relative to the scenario, reinstalls
	// that second act instead (it carries SecondActAnnotation naming the
	// scenario, so it never runs as a lane of its own).
	ReinstallAnnotation = "planton.dev/e2e-reinstall"
)

// ScenarioRunsUpdateAct reports whether a scenario manifest carries a second
// act that must pass: UpgradeManifestAnnotation without
// ExpectUpgradeFailureAnnotation. An expected failure is excluded from
// proving, so it never counts as an update.
func ScenarioRunsUpdateAct(manifestPath string) bool {
	upgrade, _ := ManifestAnnotation(manifestPath, UpgradeManifestAnnotation)
	expectFailure, _ := ManifestAnnotation(manifestPath, ExpectUpgradeFailureAnnotation)
	return upgrade != "" && expectFailure == ""
}

const (
	PhaseUpgrade           Phase = "UPGRADE"
	PhaseVerifyUpgraded    Phase = "VERIFY-UPGRADED"
	PhaseUpgradeExpectFail Phase = "UPGRADE-EXPECT-FAIL"
	PhaseReinstall         Phase = "REINSTALL"
	PhaseVerifyReinstalled Phase = "VERIFY-REINSTALLED"
	PhaseDestroyAgain      Phase = "DESTROY-AGAIN"
	PhaseVerifyClnAgain    Phase = "VERIFY-CLN-AGAIN"
)

// lifecycleAnnotations reads the three lifecycle annotations and validates
// their combination.
type lifecycleAnnotations struct {
	upgradeManifest      string
	expectUpgradeFailure string
	reinstall            bool
	reinstallManifest    string             // the second act a reinstall deploys; empty reinstalls the scenario itself
	outOfBand            *outOfBandRecovery // nil unless the scenario declares the out-of-band act (outofband.go)
}

func readLifecycleAnnotations(manifestPath string) (lifecycleAnnotations, error) {
	var la lifecycleAnnotations
	upgrade, _ := ManifestAnnotation(manifestPath, UpgradeManifestAnnotation)
	if upgrade != "" {
		la.upgradeManifest = filepath.Join(filepath.Dir(manifestPath), upgrade)
		if _, err := os.Stat(la.upgradeManifest); err != nil {
			return la, errors.Wrapf(err, "%s names %q, which does not exist beside the scenario", UpgradeManifestAnnotation, upgrade)
		}
	}
	la.expectUpgradeFailure, _ = ManifestAnnotation(manifestPath, ExpectUpgradeFailureAnnotation)
	if la.expectUpgradeFailure != "" && la.upgradeManifest == "" {
		return la, errors.Errorf("%s requires %s to name the manifest whose deploy must fail", ExpectUpgradeFailureAnnotation, UpgradeManifestAnnotation)
	}
	reinstall, _ := ManifestAnnotation(manifestPath, ReinstallAnnotation)
	switch reinstall {
	case "", "false":
	case "true":
		la.reinstall = true
	default:
		la.reinstall = true
		la.reinstallManifest = filepath.Join(filepath.Dir(manifestPath), reinstall)
		if _, err := os.Stat(la.reinstallManifest); err != nil {
			return la, errors.Wrapf(err, "%s names %q, which does not exist beside the scenario", ReinstallAnnotation, reinstall)
		}
		if firstAct, _ := ManifestAnnotation(la.reinstallManifest, discovery.SecondActAnnotation); firstAct != filepath.Base(manifestPath) {
			return la, errors.Errorf("%s names %q, which must carry %s: %s, so discovery never runs it as a lane of its own",
				ReinstallAnnotation, reinstall, discovery.SecondActAnnotation, filepath.Base(manifestPath))
		}
	}
	if value, _ := ManifestAnnotation(manifestPath, OutOfBandDeleteAnnotation); value != "" {
		recovery, err := parseOutOfBandRecovery(value)
		if err != nil {
			return la, err
		}
		la.outOfBand = recovery
	}
	return la, nil
}

// bindManifest points the engine at a manifest: the Pulumi lane gets a fresh
// iac-input file, the Terraform lane a regenerated terraform.tfvars (and
// provider override) in its existing working directory, and either lane the
// files the manifest's spec names, staged (stageAssets). runValidate binds the
// first manifest this way; the lifecycle lanes rebind for the second and
// restore the first afterwards, so destroy always runs against the inputs
// that built what it destroys.
func bindManifest(tc *provider.KindTestContext, manifestPath string) error {
	providerConfig, err := laneProviderConfig(tc, manifestPath)
	if err != nil {
		return errors.Wrap(err, "provider configuration for the lane")
	}
	tc.BoundManifestPath = manifestPath
	switch tc.Engine {
	case "pulumi":
		iacInputPath, err := BuildIacInput(manifestPath, providerConfig)
		if err != nil {
			return errors.Wrap(err, "cannot build IaC input from manifest")
		}
		tc.IacInputFilePath = iacInputPath
		if err := stageAssets(tc, manifestPath, nil); err != nil {
			return err
		}
	case "terraform":
		if tc.TerraformWorkDir == "" {
			return errors.New("terraform working directory not prepared (runValidate must run first)")
		}
		input, err := BuildTerraformInput(manifestPath, tc.TerraformWorkDir, providerConfig)
		if err != nil {
			return errors.Wrap(err, "cannot build terraform input from manifest")
		}
		tc.TerraformOpts = BuildTerratestOptions(tc.T, tc.TerraformWorkDir, input.TfvarsPath, input.EnvVars)
		if err := stageAssets(tc, manifestPath, input.EnvVars); err != nil {
			return err
		}
	default:
		return errors.Errorf("unsupported engine: %s", tc.Engine)
	}
	return nil
}

// prepareSecondAct turns the second act's file, as authored beside the
// scenario, into the manifest the upgrade deploys: its tokens expand to the
// FIRST act's values (the same run id, scenario slug and lane clock, so a name
// built from them names the same object and only the declared fields change),
// its ${E2E_SETUP:NAME} tokens to the values the setup script published,
// and its value_from refs resolve against the same deployed prerequisites.
// Without this, a second act could only be written for a scenario that
// carries neither tokens nor refs.
func prepareSecondAct(path, runID, firstActScenario string, clock time.Time, depOutputs DependencyOutputs, setupValues map[string]string) (string, error) {
	expanded, err := ExpandManifestTokens(path, runID, firstActScenario, clock)
	if err != nil {
		return "", errors.Wrap(err, "expanding the second act's tokens")
	}
	// The values the scenario's setup script published (a package's digest,
	// the backup a seed just wrote) mean the same in the second act as in
	// the first.
	if len(setupValues) > 0 {
		if expanded, err = expandSetupTokens(expanded, setupValues); err != nil {
			return "", errors.Wrap(err, "expanding the second act's setup values")
		}
	}
	resolved, err := ResolveManifestRefs(expanded, depOutputs)
	if err != nil {
		return "", errors.Wrap(err, "resolving the second act's references from the prerequisites' outputs")
	}
	// A first-act output token is expanded in place right before the second
	// deploy (expandFirstActOutputs), so the act must be a copy of its own,
	// never the committed file.
	if resolved == path {
		raw, err := os.ReadFile(path)
		if err != nil {
			return "", errors.Wrapf(err, "reading the second act %s", path)
		}
		if strings.Contains(string(raw), firstActOutputTokenPrefix) {
			dir, err := os.MkdirTemp("", "planton-e2e-second-act-*")
			if err != nil {
				return "", errors.Wrap(err, "creating a folder for the second act")
			}
			resolved = filepath.Join(dir, filepath.Base(path))
			if err := os.WriteFile(resolved, raw, 0o600); err != nil {
				return "", errors.Wrap(err, "copying the second act")
			}
		}
	}
	return resolved, nil
}

// firstActOutputTokenPrefix opens a ${E2E_FIRST_ACT_OUTPUT:key} token.
const firstActOutputTokenPrefix = "${E2E_FIRST_ACT_OUTPUT:"

// firstActOutputToken matches ${E2E_FIRST_ACT_OUTPUT:key}; a key is a
// flattened output path (letters, digits, underscores, dots, brackets).
var firstActOutputToken = regexp.MustCompile(`\$\{E2E_FIRST_ACT_OUTPUT:([A-Za-z0-9_.\[\]-]+)\}`)

// expandFirstActOutputs rewrites a prepared second act in place, replacing
// each ${E2E_FIRST_ACT_OUTPUT:key} with the first act's output of that key.
// Every token must resolve: a key the first act did not output names the
// keys it did.
func expandFirstActOutputs(path string, outputs map[string]string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return errors.Wrapf(err, "reading the second act %s", path)
	}
	if !strings.Contains(string(raw), firstActOutputTokenPrefix) {
		return nil
	}
	var missing []string
	expanded := firstActOutputToken.ReplaceAllStringFunc(string(raw), func(token string) string {
		key := firstActOutputToken.FindStringSubmatch(token)[1]
		value, ok := outputs[key]
		if !ok || value == "" {
			missing = append(missing, key)
			return token
		}
		return value
	})
	if len(missing) > 0 {
		known := make([]string, 0, len(outputs))
		for k := range outputs {
			known = append(known, k)
		}
		sort.Strings(known)
		return errors.Errorf("the second act names first-act outputs the first act did not output: %s (it output: %s)",
			strings.Join(missing, ", "), strings.Join(known, ", "))
	}
	if idx := strings.Index(expanded, firstActOutputTokenPrefix); idx >= 0 {
		return errors.Errorf("the second act carries a malformed first-act output token near %q", expanded[idx:min(len(expanded), idx+60)])
	}
	return errors.Wrapf(os.WriteFile(path, []byte(expanded), 0o600), "writing the expanded second act %s", path)
}

// runUpgrade deploys the second manifest against the same stack, and says
// what the update did to the deployed resource (observeUpdateAct), read from
// the engine's plan before the apply. An update can be the first call of a
// permission (a rule patched, a description changed), so it waits out a grant
// still propagating as the first deploy does.
func runUpgrade(tc *provider.KindTestContext, harness provider.Harness, upgradeManifest string) (string, error) {
	if err := expandFirstActOutputs(upgradeManifest, tc.FlatOutputs); err != nil {
		return "", err
	}
	if err := bindManifest(tc, upgradeManifest); err != nil {
		return "", errors.Wrap(err, "binding the upgrade manifest")
	}
	act, err := observeUpdateAct(tc)
	if err != nil {
		// The proof then claims an update ran, never how: the act is not
		// guessed.
		lanef(tc.T, "  [upgrade] WARN: what the update does could not be read from its plan: %v", err)
	}
	return act, errors.Wrap(deployWhileGrantsPropagate(tc, harness, func() error { return runDeploy(tc) }), "the upgrade deploy failed")
}

// runUpgradeExpectFailure deploys the second manifest expecting the engine to
// refuse it, hands the error to the harness for cause pinning, and restores
// the first manifest's inputs whatever happens, so the destroy that follows
// tears down what the first deploy built.
func runUpgradeExpectFailure(ctx context.Context, tc *provider.KindTestContext, harness provider.Harness,
	upgradeManifest, expectation, originalManifest string) (err error) {
	defer func() {
		if restoreErr := bindManifest(tc, originalManifest); restoreErr != nil && err == nil {
			err = errors.Wrap(restoreErr, "restoring the original manifest after the expected upgrade failure")
		}
	}()

	fv, ok := harness.(provider.DeployFailureVerifier)
	if !ok {
		return errors.Errorf("scenario expects an upgrade failure (%s) but the %s harness does not implement provider.DeployFailureVerifier",
			expectation, tc.Provider)
	}
	if expandErr := expandFirstActOutputs(upgradeManifest, tc.FlatOutputs); expandErr != nil {
		return expandErr
	}
	if bindErr := bindManifest(tc, upgradeManifest); bindErr != nil {
		return errors.Wrap(bindErr, "binding the upgrade manifest")
	}
	deployErr := failure.AnnotateError(runDeploy(tc))
	if deployErr == nil {
		return errors.Errorf("the scenario expects the upgrade to fail (%s), but it succeeded", expectation)
	}
	upgradeCtx := context.WithValue(ctx, provider.ManifestPathKey{}, upgradeManifest)
	return errors.Wrap(fv.VerifyExpectedDeployFailure(upgradeCtx, tc, expectation, deployErr),
		"the upgrade failed as expected, but the failure could not be attributed to the expected cause")
}

// runReinstall deploys the bound manifest (the original, or the reinstall's
// second act) after a verified destroy.
// The Terraform state is empty and the Pulumi stack exists with no
// resources, so this is a plain deploy from the engine's point of view; what
// it proves is on the cluster (kept resources adopted, nothing conflicting).
func runReinstall(tc *provider.KindTestContext) error {
	if tc.Engine == "terraform" {
		if _, ok := tc.TerraformOpts.(*tt.Options); !ok {
			return errors.New("terraform options not initialized (runValidate must run first)")
		}
	}
	return errors.Wrap(runDeploy(tc), "the reinstall deploy failed")
}
