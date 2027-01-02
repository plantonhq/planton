package runner

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	tt "github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/e2e/framework/provider"
	"github.com/plantonhq/planton/pkg/catalogkindreflect"
)

// Phase represents a stage in the E2E test lifecycle.
type Phase string

const (
	PhaseDepsUp      Phase = "DEPENDENCIES-UP"
	PhaseSetup       Phase = "SETUP"
	PhaseValidate    Phase = "VALIDATE"
	PhaseDeploy      Phase = "DEPLOY"
	PhaseIdempotency Phase = "IDEMPOTENCY"
	PhaseVerifyOut   Phase = "VERIFY-OUT"
	PhaseVerifyRes   Phase = "VERIFY-RES"
	PhaseImportRT    Phase = "IMPORT-RT"
	PhaseDestroy     Phase = "DESTROY"
	PhaseVerifyCln   Phase = "VERIFY-CLN"
	PhaseDepsDn      Phase = "DEPENDENCIES-DOWN"

	// Failure-mode phases (see failuremode.go): DEPLOY-EXPECT-FAIL replaces
	// DEPLOY when the scenario expects the deploy itself to fail;
	// VERIFY-CAUSE follows VERIFY-RES when the scenario's workload fails by
	// design and the failure's cause must be pinned.
	PhaseExpectFail  Phase = "DEPLOY-EXPECT-FAIL"
	PhaseVerifyCause Phase = "VERIFY-CAUSE"
)

// PhaseResult captures the outcome of a single lifecycle phase.
type PhaseResult struct {
	Phase    Phase
	Passed   bool
	Duration time.Duration
	Error    error
}

// TestResult captures the full 6-phase lifecycle outcome for a kind.
type TestResult struct {
	Kind     string
	Engine   string
	Phases   []PhaseResult
	Passed   bool
	Duration time.Duration
}

// RunKindTest executes the E2E lifecycle for a single kind.
// If the kind has dependencies (registry prerequisites), they are deployed
// first and torn down last, wrapping the standard 6-phase lifecycle.
func RunKindTest(ctx context.Context, tc *provider.KindTestContext, harness provider.Harness) *TestResult {
	start := time.Now()
	result := &TestResult{
		Kind:   tc.Kind,
		Engine: tc.Engine,
		Passed: true,
	}

	// A kind that declares the engines it runs on is never deployed on another, whatever the
	// lane or PLANTON_E2E_TF_BINARY asks for -- the same refusal the CLI gives.
	if err := requireLaneEngine(tc.Kind, tc.Engine); err != nil {
		result.Passed = false
		result.Phases = append(result.Phases, PhaseResult{Phase: PhaseValidate, Passed: false, Error: err})
		result.Duration = time.Since(start)
		return result
	}

	// In prove mode (prove.go) every lane writes what it proved for the
	// prover; a scenario that cannot prove its manifest sufficient (one that
	// expects a failure, or deploys as some other identity) does not run.
	prove := newProveRecorder(tc, tc.ManifestPath)
	if ProveMode() {
		if reason := proveExclusion(tc); reason != "" {
			lanef(tc.T, "  [prove] not proving with this scenario: %s", reason)
			prove.result.Excluded = reason
			prove.write(false)
			result.Duration = time.Since(start)
			return result
		}
		// The identity's cleanup is deferred later, so it runs first: a lane
		// whose cleanup failed the test is never recorded as passed.
		defer func() { prove.write(result.Passed && (tc.T == nil || !tc.T.Failed())) }()
	}

	// Expand per-run unique-id tokens before anything parses the manifest, so
	// identifiers that cloud providers reserve across soft-delete windows get a
	// fresh value on every run (and on each engine within a run).
	expandRunID := EngineScopedRunID(tc.RunID, tc.Engine)
	// The scenario file as authored: lifecycle annotations name files beside
	// IT, and a second act is expanded the way this one is (see
	// prepareSecondAct), so both acts must start from the source.
	sourceManifest := tc.ManifestPath
	laneClock := LaneClock()
	expandedPath, err := ExpandManifestTokens(tc.ManifestPath, expandRunID, ScenarioSlug(tc.ManifestPath), laneClock)
	if err != nil {
		result.Passed = false
		result.Phases = append(result.Phases, PhaseResult{
			Phase:  PhaseValidate,
			Passed: false,
			Error:  errors.Wrap(err, "failed to expand manifest tokens"),
		})
		result.Duration = time.Since(start)
		return result
	}
	tc.ManifestPath = expandedPath

	verifyCtx := verifyContext(ctx, tc.ManifestPath, nil)

	// Phase 0: deploy dependencies (registry prerequisites merged with any the
	// scenario manifest declares via its e2e-prerequisites annotation)
	var dependencyStates []DependencyState
	// depOutputs resolves the scenario's value_from refs; a second act's
	// manifest resolves against the same outputs (prepareSecondAct).
	var depOutputs DependencyOutputs
	if tc.RepoRoot != "" {
		depStart := time.Now()
		var err error
		// The engine-scoped id is passed down so prerequisite manifests expand to
		// the same values as the scenario under test (their tokens must line up),
		// and so each engine's prerequisite deploys get distinct identifiers.
		dependencyStates, err = DeployDependencies(ctx, tc.T, tc.RepoRoot, tc.Provider, tc.Kind, tc.ManifestPath, tc.BackendURL, expandRunID, laneClock, harness)
		pr := PhaseResult{
			Phase:    PhaseDepsUp,
			Duration: time.Since(depStart),
			Passed:   err == nil,
			Error:    err,
		}
		if len(dependencyStates) > 0 || err != nil {
			result.Phases = append(result.Phases, pr)
		}
		if err != nil {
			result.Passed = false
			// The run already failed, but a teardown failure still gets its own
			// phase entry: it means prerequisite resources may be leaking.
			if tdErr := TeardownDependencies(dependencyStates); tdErr != nil {
				result.Phases = append(result.Phases, PhaseResult{
					Phase:  PhaseDepsDn,
					Passed: false,
					Error:  tdErr,
				})
			}
			result.Duration = time.Since(start)
			return result
		}

		// Resolve the kind manifest's value_from refs against the deployed
		// prerequisites' outputs -- the orchestrator's resolution step, performed
		// here so a composed topology (e.g. subnet -> vpc) can be tested standalone.
		if len(dependencyStates) > 0 {
			depOutputs = make(DependencyOutputs, len(dependencyStates))
			for _, depState := range dependencyStates {
				kind := catalogkindreflect.KindFromString(depState.Dependency.KindSlug)
				if depOutputs[kind] == nil {
					depOutputs[kind] = make(map[string]map[string]interface{})
				}
				depOutputs[kind][depState.ManifestName] = depState.Referable
			}
			resolvedPath, resolveErr := ResolveManifestRefs(tc.ManifestPath, depOutputs)
			if resolveErr != nil {
				result.Passed = false
				result.Phases = append(result.Phases, PhaseResult{
					Phase:    PhaseValidate,
					Duration: 0,
					Passed:   false,
					Error:    errors.Wrap(resolveErr, "failed to resolve manifest references from dependency outputs"),
				})
				if tdErr := TeardownDependencies(dependencyStates); tdErr != nil {
					result.Phases = append(result.Phases, PhaseResult{
						Phase:  PhaseDepsDn,
						Passed: false,
						Error:  tdErr,
					})
				}
				result.Duration = time.Since(start)
				return result
			}
			tc.ManifestPath = resolvedPath
			verifyCtx = verifyContext(ctx, tc.ManifestPath, depOutputs)
		}
	}

	// setupValues are what the setup script published, for the second act.
	var setupValues map[string]string

	// SETUP: the scenario's data-plane seeding hook (see SetupScriptAnnotation).
	// It runs after the dependency chain and reference resolution because the
	// assets it seeds live INSIDE fixtures, and before VALIDATE because a
	// seeding failure must stop the lane before any component deploy.
	if setupScript, annErr := ManifestAnnotation(tc.ManifestPath, SetupScriptAnnotation); annErr == nil && setupScript != "" {
		setupStart := time.Now()
		// The script may publish values the manifest under test consumes
		// (${E2E_SETUP:NAME} tokens -- a restore proof's "the backup the
		// seed just wrote"); the expanded copy is what every later phase
		// deploys and verifies against.
		seededPath, published, setupErr := runSetupScript(tc, setupScript, expandRunID)
		setupValues = published
		if setupErr == nil {
			tc.ManifestPath = seededPath
			verifyCtx = verifyContext(ctx, tc.ManifestPath, depOutputs)
		}
		result.Phases = append(result.Phases, PhaseResult{
			Phase:    PhaseSetup,
			Duration: time.Since(setupStart),
			Passed:   setupErr == nil,
			Error:    setupErr,
		})
		if setupErr != nil {
			result.Passed = false
			if tdErr := TeardownDependencies(dependencyStates); tdErr != nil {
				result.Phases = append(result.Phases, PhaseResult{
					Phase:  PhaseDepsDn,
					Passed: false,
					Error:  tdErr,
				})
			}
			result.Duration = time.Since(start)
			return result
		}
	}

	// Failure-mode annotations (see failuremode.go). Mutually exclusive: one
	// says the deploy itself must fail, the other presupposes it succeeds.
	expectDeployFailure, _ := ManifestAnnotation(tc.ManifestPath, ExpectDeployFailureAnnotation)
	expectedRuntimeCause, _ := ManifestAnnotation(tc.ManifestPath, ExpectedRuntimeFailureAnnotation)
	if expectDeployFailure != "" && expectedRuntimeCause != "" {
		result.Passed = false
		result.Phases = append(result.Phases, PhaseResult{
			Phase:  PhaseValidate,
			Passed: false,
			Error: errors.Errorf("scenario carries both %s and %s -- they are mutually exclusive",
				ExpectDeployFailureAnnotation, ExpectedRuntimeFailureAnnotation),
		})
		if tdErr := TeardownDependencies(dependencyStates); tdErr != nil {
			result.Phases = append(result.Phases, PhaseResult{Phase: PhaseDepsDn, Passed: false, Error: tdErr})
		}
		result.Duration = time.Since(start)
		return result
	}

	// Lifecycle annotations (see lifecycle.go): a second deploy against the
	// same stack (upgrade, or an upgrade that must be refused) and a second
	// install after the first destroy. They presuppose a successful first
	// deploy, so they never combine with expect-deploy-failure. They are read
	// before IDENTITY: a lane's identity is granted what its second act uses
	// too, and a scenario these checks refuse must not mint one.
	lifecycle, lifecycleErr := readLifecycleAnnotations(sourceManifest)
	if lifecycleErr == nil && expectDeployFailure != "" && (lifecycle.upgradeManifest != "" || lifecycle.reinstall || lifecycle.outOfBand != nil) {
		lifecycleErr = errors.Errorf("scenario carries %s together with a lifecycle annotation -- a deploy that must fail has no second act",
			ExpectDeployFailureAnnotation)
	}
	if lifecycleErr == nil && lifecycle.outOfBand != nil {
		lifecycleErr = requireOutOfBandEngine(tc.Engine)
	}
	if lifecycleErr == nil && lifecycle.upgradeManifest != "" {
		lifecycle.upgradeManifest, lifecycleErr = prepareSecondAct(lifecycle.upgradeManifest, expandRunID, ScenarioSlug(sourceManifest), laneClock, depOutputs, setupValues)
	}
	if lifecycleErr == nil && lifecycle.reinstallManifest != "" {
		lifecycle.reinstallManifest, lifecycleErr = prepareSecondAct(lifecycle.reinstallManifest, expandRunID, ScenarioSlug(sourceManifest), laneClock, depOutputs, setupValues)
	}
	if lifecycleErr != nil {
		result.Passed = false
		result.Phases = append(result.Phases, PhaseResult{Phase: PhaseValidate, Passed: false, Error: lifecycleErr})
		if tdErr := TeardownDependencies(dependencyStates); tdErr != nil {
			result.Phases = append(result.Phases, PhaseResult{Phase: PhaseDepsDn, Passed: false, Error: tdErr})
		}
		result.Duration = time.Since(start)
		return result
	}
	// IDENTITY: the identity the lane deploys as (see identity.go), created
	// after the fixtures, SETUP and the annotation checks above, before
	// VALIDATE because the binding reads it. It is handed the prepared second
	// act, because one identity deploys both acts and must hold what each
	// uses.
	identityStart := time.Now()
	identityCleanup, identityErr := provisionIdentity(ctx, tc, harness, lifecycle.upgradeManifest)
	if identityErr != nil {
		result.Passed = false
		result.Phases = append(result.Phases, PhaseResult{
			Phase:    PhaseIdentity,
			Duration: time.Since(identityStart),
			Passed:   false,
			Error:    identityErr,
		})
		if tdErr := TeardownDependencies(dependencyStates); tdErr != nil {
			result.Phases = append(result.Phases, PhaseResult{Phase: PhaseDepsDn, Passed: false, Error: tdErr})
		}
		result.Duration = time.Since(start)
		return result
	}
	// The identity outlives every phase that deploys or destroys as it (the
	// destroy must run as the same identity) and every early return below;
	// its objects live in the harness's own namespace, apart from the fixture
	// chain, so the order against DEPENDENCIES-DOWN does not matter.
	defer identityCleanup()
	if ProveMode() {
		grantCtx := ctx
		if lifecycle.upgradeManifest != "" {
			grantCtx = context.WithValue(ctx, provider.SecondActManifestPathKey{}, lifecycle.upgradeManifest)
		}
		prove.recordGrant(grantCtx, tc)
	}
	if tc.IdentityProviderConfig != "" {
		result.Phases = append(result.Phases, PhaseResult{
			Phase:    PhaseIdentity,
			Duration: time.Since(identityStart),
			Passed:   true,
		})
	}

	originalManifest := tc.ManifestPath
	// The owners' step the cloud requires before the kind's destroy, when the
	// scenario declares one (preparedestroy.go), read from the resolved first
	// act so it holds even when the deploy fails before any output exists.
	prepareDestroy := destroyPreparation(verifyCtx, tc, harness, originalManifest)

	// Phases 1-6 (7 with the opt-in import round-trip): standard lifecycle.
	type lifecyclePhase struct {
		phase Phase
		fn    func() error
	}
	var phases []lifecyclePhase
	if expectDeployFailure != "" {
		// The expected-deploy-failure lifecycle: the deploy MUST fail, the
		// harness pins the cause post-mortem (before destroy, while the
		// partially-created resource is inspectable), then the tainted stack
		// is destroyed and absence verified. Idempotency, output and resource
		// verification, and import round-trips all presuppose a successful
		// deploy and are structurally excluded.
		phases = []lifecyclePhase{
			{PhaseValidate, func() error { return runValidate(tc) }},
			{PhaseExpectFail, func() error { return runExpectDeployFailure(verifyCtx, tc, harness, expectDeployFailure) }},
			{PhaseDestroy, func() error { return runDestroyMaybeRetry(tc, prepareDestroy) }},
			{PhaseVerifyCln, func() error { return runVerifyCleanup(verifyCtx, tc, harness) }},
		}
	} else {
		phases = []lifecyclePhase{
			{PhaseValidate, func() error { return runValidate(tc) }},
			{PhaseDeploy, func() error {
				return deployWhileGrantsPropagate(tc, harness, func() error {
					return deployMaybeRetry(tc, func() error { return runDeploy(tc) })
				})
			}},
		}
		// The idempotency gate re-plans the configuration DEPLOY just applied and
		// fails on any pending change: a dirty second plan means the module and
		// the provider disagree about the applied state (the send-omitted-value /
		// Optional+Computed echo defect classes), which users would meet as a
		// perpetual diff on every re-apply. Provider profiles arm it via
		// assert_apply_idempotency; prerequisite fixtures are deliberately outside
		// its scope (they belong to other kinds' contracts).
		if tc.AssertApplyIdempotency {
			phases = append(phases, lifecyclePhase{PhaseIdempotency, func() error {
				return deployWhileGrantsPropagate(tc, harness, func() error { return runIdempotency(tc) })
			}})
		}
		phases = append(phases,
			lifecyclePhase{PhaseVerifyOut, func() error { return runVerifyOutputs(tc) }},
			lifecyclePhase{PhaseVerifyRes, func() error { return runVerifyResources(verifyCtx, tc, harness) }},
		)
		// VERIFY-CAUSE slots right after VERIFY-RES: the workload's designed
		// failure needs the deployed resource live, and its evidence (states,
		// logs) must be read before anything tears down.
		if expectedRuntimeCause != "" {
			phases = append(phases, lifecyclePhase{PhaseVerifyCause, func() error {
				return runVerifyRuntimeCause(verifyCtx, tc, harness, expectedRuntimeCause)
			}})
		}
		// REFRESH-CLEAN follows VERIFY-RES (outputs and the deployed identity are
		// known): a refresh right after the apply finds no setting changed, and
		// a setting changed through the provider's API does read as drift.
		if refreshCleanArmed(tc) {
			phases = append(phases, lifecyclePhase{PhaseRefreshClean, func() error {
				return runRefreshClean(verifyCtx, tc, harness)
			}})
		}
		// The import round-trip slots between VERIFY-RES and DESTROY: it needs the
		// deployed fixture live (imports read the real cloud) and the destroy that
		// follows tears down through the re-imported state -- itself part of the
		// proof that the blind import fully owns the resources.
		if importRoundTripEnabled(tc) {
			phases = append(phases, lifecyclePhase{PhaseImportRT, func() error {
				attributes, imported, err := importWhileGrantsPropagate(tc, harness)
				switch {
				case err != nil:
				case imported == 0:
					// Every resource the kind deploys lacks an upstream
					// importer, so adoption re-creates them: nothing was
					// imported, and the recipe stays unproven.
					prove.result.Import = ProveImportResult{Result: "skipped", Reason: "No resource this kind deploys can be imported upstream; adopting it re-creates them."}
				default:
					prove.result.Import = ProveImportResult{Result: "round_tripped", Attributes: attributes}
				}
				return err
			}})
		} else if ProveMode() {
			prove.result.Import = importNotRun(tc)
		}
		// The out-of-band act (outofband.go): the object is deleted behind
		// the engine's back, the next plan must behave as the GUIDE says, and
		// the GUIDE's recovery must bring it back before anything else runs
		// against it.
		if lifecycle.outOfBand != nil {
			recovery := lifecycle.outOfBand
			phases = append(phases,
				lifecyclePhase{PhaseOutOfBandDelete, func() error { return runOutOfBandDelete(verifyCtx, tc, harness) }},
				lifecyclePhase{PhaseDriftPlan, func() error {
					return deployWhileGrantsPropagate(tc, harness, func() error { return runDriftPlan(tc, recovery) })
				}},
				lifecyclePhase{PhaseRecover, func() error {
					return deployWhileGrantsPropagate(tc, harness, func() error { return runRecover(tc, recovery) })
				}},
				lifecyclePhase{PhaseVerifyRecovered, func() error {
					if err := runVerifyOutputs(tc); err != nil {
						return err
					}
					return runVerifyResources(verifyCtx, tc, harness)
				}},
			)
		}
		// The second act (lifecycle.go). An upgrade re-deploys the same stack
		// from the second manifest and verifies against THAT manifest; the
		// destroy that follows tears down the upgraded state. An expected
		// upgrade failure restores the first manifest's inputs before the
		// destroy, so the destroy matches what was built.
		cleanupCtx := verifyCtx
		if lifecycle.upgradeManifest != "" {
			upgradeManifest := lifecycle.upgradeManifest
			if lifecycle.expectUpgradeFailure != "" {
				expectation := lifecycle.expectUpgradeFailure
				phases = append(phases, lifecyclePhase{PhaseUpgradeExpectFail, func() error {
					return runUpgradeExpectFailure(verifyCtx, tc, harness, upgradeManifest, expectation, originalManifest)
				}})
			} else {
				upgradedCtx := verifyContext(ctx, upgradeManifest, depOutputs)
				upgradedCtx = context.WithValue(upgradedCtx, provider.FirstActManifestPathKey{}, originalManifest)
				cleanupCtx = upgradedCtx
				phases = append(phases,
					lifecyclePhase{PhaseUpgrade, func() error {
						if observer, ok := harness.(provider.UpgradeObserver); ok {
							observer.UpgradeStarting(upgradedCtx)
						}
						act, err := runUpgrade(tc, harness, upgradeManifest)
						if err == nil {
							prove.recordUpdate(act)
						}
						return err
					}},
					lifecyclePhase{PhaseVerifyUpgraded, func() error {
						if err := runVerifyOutputs(tc); err != nil {
							return err
						}
						return runVerifyResources(upgradedCtx, tc, harness)
					}},
				)
			}
		}
		phases = append(phases,
			lifecyclePhase{PhaseDestroy, func() error {
				return deployWhileGrantsPropagate(tc, harness, func() error { return runDestroyMaybeRetry(tc, prepareDestroy) })
			}},
			lifecyclePhase{PhaseVerifyCln, func() error { return runVerifyCleanup(cleanupCtx, tc, harness) }},
		)
		// The third act: the same manifest again, or the reinstall's second
		// act, on a cluster that may still carry what the first install
		// deliberately kept. A second act is verified against itself, with
		// the first act's manifest beside it, as an upgrade is.
		if lifecycle.reinstall {
			reinstallManifest, reinstallCtx := originalManifest, verifyCtx
			if lifecycle.reinstallManifest != "" {
				reinstallManifest = lifecycle.reinstallManifest
				reinstallCtx = verifyContext(ctx, reinstallManifest, depOutputs)
				reinstallCtx = context.WithValue(reinstallCtx, provider.FirstActManifestPathKey{}, originalManifest)
			}
			phases = append(phases,
				lifecyclePhase{PhaseReinstall, func() error {
					if err := bindManifest(tc, reinstallManifest); err != nil {
						return err
					}
					return runReinstall(tc)
				}},
				lifecyclePhase{PhaseVerifyReinstalled, func() error {
					if err := runVerifyOutputs(tc); err != nil {
						return err
					}
					return runVerifyResources(reinstallCtx, tc, harness)
				}},
				lifecyclePhase{PhaseDestroyAgain, func() error {
					return deployWhileGrantsPropagate(tc, harness, func() error { return runDestroyMaybeRetry(tc, prepareDestroy) })
				}},
				lifecyclePhase{PhaseVerifyClnAgain, func() error { return runVerifyCleanup(reinstallCtx, tc, harness) }},
			)
		}
	}

	for _, p := range phases {
		phaseStart := time.Now()
		err := p.fn()
		pr := PhaseResult{
			Phase:    p.phase,
			Duration: time.Since(phaseStart),
			Passed:   err == nil,
			Error:    err,
		}
		result.Phases = append(result.Phases, pr)

		var notAdoptable *notAdoptableError
		if err != nil && p.phase == PhaseImportRT && errors.As(err, &notAdoptable) {
			// The provider ships no importer and the cloud refuses a second
			// one: nothing can adopt it, for the reason the catalog states.
			// That is a fact about the kind, not a failed lane.
			lanef(tc.T, "  [import-rt] SKIP: %v", notAdoptable)
			prove.result.Import = ProveImportResult{Result: "skipped", Reason: notAdoptable.Error()}
			if restoreErr := restoreRoundTripState(tc); restoreErr != nil {
				lanef(tc.T, "  [WARN] restoring the deployed state after the import was skipped: %v", restoreErr)
			}
			result.Phases[len(result.Phases)-1].Passed = true
			result.Phases[len(result.Phases)-1].Error = nil
			continue
		}
		var unreadable *importInputsUnreadableError
		if err != nil && p.phase == PhaseImportRT && errors.As(err, &unreadable) {
			// Not a fact about the kind: put the deployed state back and
			// fail the lane as broken, so it is run again.
			if restoreErr := restoreRoundTripState(tc); restoreErr != nil {
				lanef(tc.T, "  [WARN] restoring the deployed state: %v", restoreErr)
			}
		} else if err != nil && ProveMode() && p.phase == PhaseImportRT {
			// An import that fails proves nothing about the permissions:
			// record it, put the deployed state back, and go on so the lane
			// still updates and destroys as its declared identity.
			prove.result.Import = ProveImportResult{Result: "failed", Reason: errorReason(err.Error(), 4)}
			if restoreErr := restoreRoundTripState(tc); restoreErr != nil {
				lanef(tc.T, "  [WARN] restoring the deployed state after the import failed: %v", restoreErr)
			}
			continue
		}
		if err != nil {
			result.Passed = false
			prove.recordFailure(tc, harness, p.phase, err)
			if ProveMode() {
				// The declared identity may lack exactly the delete that
				// cleans up: the cleanup runs as the harness's own identity.
				if adminErr := bindAsHarness(tc, originalManifest); adminErr != nil {
					lanef(tc.T, "  [WARN] rebinding the lane as the harness for cleanup: %v", adminErr)
				}
			}
			switch p.phase {
			case PhaseDeploy, PhaseIdempotency, PhaseVerifyOut, PhaseVerifyRes, PhaseVerifyCause, PhaseRefreshClean, PhaseImportRT, PhaseExpectFail,
				PhaseUpgrade, PhaseVerifyUpgraded, PhaseUpgradeExpectFail, PhaseReinstall, PhaseVerifyReinstalled,
				PhaseOutOfBandDelete, PhaseDriftPlan, PhaseRecover, PhaseVerifyRecovered:
				// A failed DEPLOY-EXPECT-FAIL needs the cleanup destroy on BOTH
				// branches: an unexpected deploy success leaves live resources,
				// and a failed post-mortem leaves the tainted partial stack.
				cleanupErr := runDestroyMaybeRetry(tc, prepareDestroy)
				if cleanupErr != nil {
					lanef(tc.T, "  [WARN] cleanup destroy also failed: %v", cleanupErr)
				}
			case PhaseDestroy, PhaseDestroyAgain:
				// A refused destroy as the declared identity is the finding;
				// the harness still removes what the lane made.
				if ProveMode() {
					if cleanupErr := runDestroyMaybeRetry(tc, prepareDestroy); cleanupErr != nil {
						lanef(tc.T, "  [WARN] cleanup destroy as the harness also failed: %v", cleanupErr)
					}
				}
			}
			break
		}
	}

	// What the provider made on the lane's behalf, which neither engine's
	// destroy removes (see dependents.go), goes before the fixtures it may
	// hold on to.
	if release := releaseDependents(verifyCtx, tc, harness, originalManifest); release != nil {
		result.Phases = append(result.Phases, *release)
		if !release.Passed {
			result.Passed = false
		}
	}

	// Phase 7: teardown dependencies in reverse order. A teardown failure
	// FAILS the run even when every lifecycle phase passed: it means
	// prerequisite provider resources may still exist, and a green result would
	// hide that leak until someone audits the account.
	if len(dependencyStates) > 0 {
		depStart := time.Now()
		tdErr := TeardownDependencies(dependencyStates)
		result.Phases = append(result.Phases, PhaseResult{
			Phase:    PhaseDepsDn,
			Duration: time.Since(depStart),
			Passed:   tdErr == nil,
			Error:    tdErr,
		})
		if tdErr != nil {
			result.Passed = false
		}
	}

	// Clean up Terraform working directory if one was created
	if tc.TerraformCleanup != nil {
		tc.TerraformCleanup()
	}

	result.Duration = time.Since(start)
	return result
}

func runValidate(tc *provider.KindTestContext) error {
	if tc.ManifestPath == "" {
		return errors.New("manifest path is empty")
	}

	// The Terraform lane needs its isolated module copy before any manifest
	// can be bound to it; the Pulumi lane runs in place.
	if tc.Engine == "terraform" {
		workDir, cleanup, err := PrepareWorkDir(tc.ModuleDir)
		if err != nil {
			return errors.Wrap(err, "validation failed: cannot prepare terraform working directory")
		}
		tc.TerraformWorkDir = workDir
		tc.TerraformCleanup = cleanup
	}

	// Binding the manifest (the provider-config fixture, the IaC input or
	// the tfvars) is shared with the lifecycle lanes, which rebind a second
	// manifest to the same stack the same way.
	if err := bindManifest(tc, tc.ManifestPath); err != nil {
		if tc.TerraformCleanup != nil {
			tc.TerraformCleanup()
		}
		return errors.Wrap(err, "validation failed")
	}
	return nil
}

func runDeploy(tc *provider.KindTestContext) error {
	switch tc.Engine {
	case "pulumi":
		laneEnv, err := laneEngineEnv(tc)
		if err != nil {
			return err
		}
		if _, err = PulumiDeploy(tc.ModuleDir, tc.StackName, tc.BackendURL, tc.IacInputFilePath, laneEnv...); err != nil {
			return err
		}
		return publishPackage(tc, laneEnv)
	case "terraform":
		opts, ok := tc.TerraformOpts.(*tt.Options)
		if !ok || opts == nil {
			return errors.New("terraform options not initialized (runValidate must run first)")
		}
		if _, err := TerraformDeploy(tc.T, opts); err != nil {
			return err
		}
		env := make([]string, 0, len(opts.EnvVars))
		for key, value := range opts.EnvVars {
			env = append(env, key+"="+value)
		}
		return publishPackage(tc, env)
	default:
		return errors.Errorf("unsupported engine: %s", tc.Engine)
	}
}

// runIdempotency re-plans the configuration runDeploy just applied and fails
// on any pending change. See the phase-insertion comment in RunKindTest
// for why this gate exists and what a failure means.
func runIdempotency(tc *provider.KindTestContext) error {
	switch tc.Engine {
	case "pulumi":
		laneEnv, err := laneEngineEnv(tc)
		if err != nil {
			return err
		}
		_, err = PulumiPreviewExpectNoChanges(tc.ModuleDir, tc.StackName, tc.BackendURL, tc.IacInputFilePath, laneEnv...)
		return err
	case "terraform":
		opts, ok := tc.TerraformOpts.(*tt.Options)
		if !ok || opts == nil {
			return errors.New("terraform options not initialized (runValidate must run first)")
		}
		_, err := TerraformPlanNoChanges(tc.T, opts)
		return err
	default:
		return errors.Errorf("unsupported engine: %s", tc.Engine)
	}
}

func runVerifyOutputs(tc *provider.KindTestContext) error {
	switch tc.Engine {
	case "pulumi":
		outputJSON, err := PulumiOutputs(tc.ModuleDir, tc.StackName, tc.BackendURL)
		if err != nil {
			return errors.Wrap(err, "failed to retrieve pulumi stack outputs")
		}
		rawOutputs, parseErr := parsePulumiOutputs(outputJSON)
		if parseErr != nil {
			return errors.Wrap(parseErr, "failed to parse pulumi stack outputs JSON")
		}
		tc.Outputs = rawOutputs

	case "terraform":
		opts, ok := tc.TerraformOpts.(*tt.Options)
		if !ok || opts == nil {
			return errors.New("terraform options not initialized (runValidate must run first)")
		}
		rawOutputs, err := TerraformOutputs(tc.T, opts)
		if err != nil {
			return errors.Wrap(err, "failed to retrieve terraform outputs")
		}
		tc.Outputs = rawOutputs

	default:
		return nil
	}

	if len(tc.Outputs) == 0 {
		lanef(tc.T, "  [outputs] %s: no outputs captured, skipping transformation validation", tc.Kind)
		return nil
	}

	msg, flatOutputs, err := VerifyOutputTransformation(tc.Kind, tc.Outputs, tc.ModuleDir)
	if err != nil {
		return err
	}
	tc.FlatOutputs = flatOutputs
	tc.TransformedOutputs = msg
	return nil
}

func runVerifyResources(ctx context.Context, tc *provider.KindTestContext, harness provider.Harness) error {
	return harness.VerifyDeployed(ctx, tc.Kind, tc.Outputs)
}

// DestroyRetryAnnotation opts ONE scenario into bounded destroy retries; its
// value MUST state the reason (an empty value does not opt in). It exists for
// resource classes whose provider DELETE is refused for a bounded window by
// the cloud itself, so the engine's destroy fails no matter how correct the
// module is and succeeds verbatim once the window passes -- exactly what a
// human operator would do by re-running destroy. First user: Cloudflare
// email-routing destination addresses, whose delete answers 400 code 2032
// "Destination address has been created too recently" until ~10 minutes
// after create (measured 2026-08-26: refused at 9m14s, accepted at 10m15s).
// The retry is deliberately dumb -- full destroy re-runs on a fixed interval
// under a fixed budget -- because parsing engine output for specific error
// codes would couple the runner to provider error text. Scenarios without
// the annotation keep the single-attempt behavior, so a genuine destroy bug
// still fails loudly everywhere else.
const DestroyRetryAnnotation = "planton.dev/e2e-destroy-retry"

// DeployRetryAnnotation opts ONE scenario into bounded deploy retries, the
// deploy-side twin of DestroyRetryAnnotation; its value MUST state the
// reason (an empty value does not opt in). It exists for a create the cloud
// refuses for a while after something the resource depends on was created,
// with no state the module could wait on, so the deploy succeeds verbatim on
// a re-apply -- exactly what the kind's GUIDE tells a person to do. First
// user: a Vertex AI Search filter or boost control, which Google refuses with
// "Unsupported field" for a field its data store's new schema indexes (four
// first applies in six on 2026-11-19, each accepted a minute later). The retry is as dumb as the destroy one, for the same reason, and
// scenarios without the annotation keep one attempt, so a real deploy bug
// still fails at once.
const DeployRetryAnnotation = "planton.dev/e2e-deploy-retry"

var (
	deployRetryInterval = 60 * time.Second
	deployRetryBudget   = 6 * time.Minute
)

// deployMaybeRetry runs deploy once, then -- only for scenarios carrying
// DeployRetryAnnotation -- re-runs it on deployRetryInterval until it succeeds
// or deployRetryBudget elapses, printing the declared reason each time.
func deployMaybeRetry(tc *provider.KindTestContext, deploy func() error) error {
	err := deploy()
	if err == nil {
		return nil
	}
	reason, annErr := ManifestAnnotation(tc.ManifestPath, DeployRetryAnnotation)
	if annErr != nil || reason == "" {
		return err
	}
	deadline := time.Now().Add(deployRetryBudget)
	for attempt := 2; time.Now().Before(deadline); attempt++ {
		lanef(tc.T, "  [deploy-retry] attempt %d in %s (scenario-declared: %s); last error: %v",
			attempt, deployRetryInterval, reason, err)
		time.Sleep(deployRetryInterval)
		if err = deploy(); err == nil {
			return nil
		}
	}
	return errors.Wrapf(err, "deploy still failing after the %s retry budget", deployRetryBudget)
}

const (
	destroyRetryInterval = 60 * time.Second
	destroyRetryBudget   = 15 * time.Minute
)

// runDestroyMaybeRetry runs destroy once (after the scenario's destroy
// preparation, when it declares one), then -- only for scenarios carrying
// DestroyRetryAnnotation -- keeps re-running it on destroyRetryInterval until
// it succeeds or destroyRetryBudget elapses. Every retry prints the declared
// reason so the lane log records why the phase is waiting.
func runDestroyMaybeRetry(tc *provider.KindTestContext, prepare func() error) error {
	destroy := func() error { return runDestroy(tc) }
	err := destroyAttempt(prepare, destroy)
	if err == nil {
		return nil
	}
	// A destroy cut off by the machine itself (a dropped network, a lid
	// closed on battery, a sign-in that lapsed for a moment) is run again
	// while the resource is still there: tearing the dependencies down
	// first only fails on them, since they cannot go before it.
	for attempt := 1; err != nil && transientEngineError(err) && attempt <= transientDestroyRetries; attempt++ {
		lanef(tc.T, "  [destroy-retry] the destroy was cut off by a passing network or sign-in failure; running it again in %s (retry %d): %v",
			transientDestroyRetryInterval, attempt, err)
		time.Sleep(transientDestroyRetryInterval)
		err = destroyAttempt(prepare, destroy)
	}
	if err == nil {
		return nil
	}
	reason, annErr := ManifestAnnotation(tc.ManifestPath, DestroyRetryAnnotation)
	if annErr != nil || reason == "" {
		return err
	}
	deadline := time.Now().Add(destroyRetryBudget)
	for attempt := 2; time.Now().Before(deadline); attempt++ {
		lanef(tc.T, "  [destroy-retry] attempt %d in %s (scenario-declared: %s); last error: %v",
			attempt, destroyRetryInterval, reason, err)
		time.Sleep(destroyRetryInterval)
		if err = destroyAttempt(prepare, destroy); err == nil {
			return nil
		}
	}
	return errors.Wrapf(err, "destroy still failing after the %s retry budget", destroyRetryBudget)
}

// destroyAttempt takes the scenario's destroy preparation (nil when it
// declares none) and then the destroy; a failed preparation fails the
// attempt, since the destroy it guards would be refused.
func destroyAttempt(prepare, destroy func() error) error {
	if prepare != nil {
		if err := prepare(); err != nil {
			return err
		}
	}
	return destroy()
}

func runDestroy(tc *provider.KindTestContext) error {
	switch tc.Engine {
	case "pulumi":
		laneEnv, err := laneEngineEnv(tc)
		if err != nil {
			return err
		}
		if _, err := PulumiDestroy(tc.ModuleDir, tc.StackName, tc.BackendURL, tc.IacInputFilePath, laneEnv...); err != nil {
			return err
		}
		return PulumiRemoveStack(tc.ModuleDir, tc.StackName, tc.BackendURL)
	case "terraform":
		opts, ok := tc.TerraformOpts.(*tt.Options)
		if !ok || opts == nil {
			return errors.New("terraform options not initialized")
		}
		_, err := TerraformDestroy(tc.T, opts)
		return err
	default:
		return errors.Errorf("unsupported engine: %s", tc.Engine)
	}
}

func runVerifyCleanup(ctx context.Context, tc *provider.KindTestContext, harness provider.Harness) error {
	return harness.VerifyDestroyed(ctx, tc.Kind)
}

// parsePulumiOutputs converts the JSON string from `pulumi stack output --json`
// into a map[string]interface{} compatible with tc.Outputs.
func parsePulumiOutputs(outputJSON string) (map[string]interface{}, error) {
	if outputJSON == "" {
		return nil, nil
	}
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(outputJSON), &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// Bounds on running a destroy again after a passing failure of the machine's
// own network or sign-in (transientEngineError).
var (
	transientDestroyRetries       = 3
	transientDestroyRetryInterval = 2 * time.Minute
)

// transientEnginePatterns are failures of the path to the cloud, not of the
// cloud's answer: the engine never reached the provider, or its credentials
// lapsed for a moment.
var transientEnginePatterns = []string{
	"dial tcp", "no such host", "i/o timeout", "connection reset by peer", "connection refused",
	"TLS handshake timeout", "network is unreachable", "context deadline exceeded",
	"ExpiredToken", "RequestExpired", "AADSTS7000215", "failed to refresh cached credentials",
}

// transientEngineError reports whether an engine step failed on the path to
// the cloud rather than on the cloud's answer.
func transientEngineError(err error) bool {
	text := err.Error()
	for _, p := range transientEnginePatterns {
		if strings.Contains(text, p) {
			return true
		}
	}
	return false
}
