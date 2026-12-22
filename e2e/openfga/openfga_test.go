//go:build e2e

package openfga

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	openfgae2e "github.com/plantonhq/planton/catalog/openfga/aa_e2e"
	"github.com/plantonhq/planton/e2e/framework/discovery"
	"github.com/plantonhq/planton/e2e/framework/provider"
	"github.com/plantonhq/planton/e2e/framework/runner"
	profilepkg "github.com/plantonhq/planton/pkg/e2e/profile"
	kindv1 "github.com/plantonhq/planton/qa/catalogkinde2eprofile/v1"
)

// tofuEngine is the framework's engine for every HCL lane. It runs the tofu binary by default,
// and the runner refuses any other binary for a kind that declares OpenTofu only.
const tofuEngine = "terraform"

var (
	testHarness            *openfgae2e.Harness
	repoRoot               string
	runID                  string
	assertApplyIdempotency bool
)

// TestMain starts the test process's own OpenFGA server (Docker) before any lane runs, and
// removes it after the last. A server that never comes up exits here. OpenFGA kinds run on
// OpenTofu only, and so do their prerequisites, so no Pulumi backend is prepared.
func TestMain(m *testing.M) {
	var err error
	repoRoot, err = filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to resolve repo root: %v\n", err)
		os.Exit(1)
	}

	runID = uuid.New().String()[:8]

	providerProfile, err := profilepkg.LoadProviderProfile(repoRoot, "openfga")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load OpenFGA provider E2E profile: %v\n", err)
		os.Exit(1)
	}
	assertApplyIdempotency = providerProfile.GetSpec().GetAssertApplyIdempotency()

	testHarness = openfgae2e.NewHarness(runID)
	ctx := context.Background()
	if err := testHarness.Setup(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "failed to set up the OpenFGA harness: %v\n", err)
		os.Exit(1)
	}
	if err := testHarness.CleanLaneIdentities(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "failed to remove leftover lane identities: %v\n", err)
		_ = testHarness.Teardown(ctx)
		os.Exit(1)
	}

	code := m.Run()

	if err := testHarness.Teardown(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to tear down the OpenFGA harness: %v\n", err)
	}

	os.Exit(code)
}

// One entrypoint per OpenFGA kind, named Test + registry kind name + _Tofu: the matrix builder
// derives the suffix from the profile's validated_provisioners, which for these kinds is tofu.

func TestOpenFgaStore_Tofu(t *testing.T) {
	runAllScenariosForKind(t, "openfgastore")
}

func TestOpenFgaAuthorizationModel_Tofu(t *testing.T) {
	runAllScenariosForKind(t, "openfgaauthorizationmodel")
}

func TestOpenFgaRelationshipTuple_Tofu(t *testing.T) {
	runAllScenariosForKind(t, "openfgarelationshiptuple")
}

// runAllScenariosForKind discovers and runs every E2E scenario of an OpenFGA kind.
func runAllScenariosForKind(t *testing.T, kindDir string) {
	t.Helper()

	if cp, err := profilepkg.LoadKindProfile(repoRoot, "openfga", kindDir); err == nil && cp.Spec != nil {
		if reason := runner.ProfileSkipReason(cp.Spec); reason != "" {
			t.Skipf("kind %s E2E profile status is %s: %s", kindDir, cp.Spec.Status, reason)
		}
		// real_cluster has no meaning for a provider served from a local
		// container; a profile carrying it is a mistake that must skip loudly.
		if cp.Spec.Status == kindv1.CatalogKindE2EProfileSpec_real_cluster {
			t.Skipf("kind %s E2E profile status is %s: OpenFGA lanes run against a local server, never a real cluster", kindDir, cp.Spec.Status)
		}
	}

	moduleDir, err := discovery.ModuleDir(repoRoot, "openfga", kindDir, tofuEngine)
	if err != nil {
		t.Fatalf("failed to locate the %s OpenTofu module: %v", kindDir, err)
	}
	if !fileExists(moduleDir) {
		t.Skipf("kind %s OpenTofu module not found at %s", kindDir, moduleDir)
	}

	scenarios, err := discovery.DiscoverTestScenarios(repoRoot, "openfga", kindDir)
	if err != nil {
		t.Fatalf("failed to discover test scenarios for %s: %v", kindDir, err)
	}
	if len(scenarios) == 0 {
		t.Skipf("no test scenarios found for %s", kindDir)
	}

	t.Logf("Discovered %d scenarios for %s [tofu]", len(scenarios), kindDir)
	for _, scenario := range scenarios {
		scenario := scenario
		t.Run(scenario.Name, func(t *testing.T) {
			runSingleScenario(t, kindDir, moduleDir, scenario)
		})
	}
}

func runSingleScenario(t *testing.T, kindDir, moduleDir string, scenario discovery.TestScenario) {
	t.Helper()

	// A scenario that needs an owner-arranged value declares it with the required-env
	// annotation, and skips honestly where the environment does not carry it.
	if missing, err := runner.ScenarioMissingRequiredEnv(scenario.ManifestPath); err != nil {
		t.Fatalf("reading required-env declaration for scenario %s/%s: %v", kindDir, scenario.Name, err)
	} else if len(missing) > 0 {
		t.Skipf("scenario %s/%s needs owner-arranged environment variables that are unset: %s (per %s)",
			kindDir, scenario.Name, strings.Join(missing, ", "), runner.ScenarioRequiredEnvAnnotation)
	}

	tc := &provider.KindTestContext{
		Kind:                   kindDir,
		Provider:               "openfga",
		Engine:                 tofuEngine,
		ModuleDir:              moduleDir,
		ManifestPath:           scenario.ManifestPath,
		RepoRoot:               repoRoot,
		RunID:                  runID,
		T:                      t,
		AssertApplyIdempotency: assertApplyIdempotency,
	}

	result := runner.RunKindTest(context.Background(), tc, testHarness)
	for _, phase := range result.Phases {
		status := "PASS"
		if !phase.Passed {
			status = "FAIL"
		}
		t.Logf("  %s: %s (%s)", phase.Phase, status, phase.Duration)
		if phase.Error != nil {
			t.Logf("    Error: %v", phase.Error)
		}
	}
	if !result.Passed {
		t.Fatalf("scenario %s/%s [tofu] failed (total: %s)", kindDir, scenario.Name, result.Duration)
	}
	t.Logf("scenario %s/%s [tofu] passed (total: %s)", kindDir, scenario.Name, result.Duration)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
