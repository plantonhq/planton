package runner

import (
	"context"
	stderrors "errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	tt "github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/e2e/framework/provider"
	"github.com/plantonhq/planton/internal/manifest"
	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/iac/provisioner"
	"github.com/plantonhq/planton/shared/catalogkind"
	"google.golang.org/protobuf/reflect/protoreflect"
	"sigs.k8s.io/yaml"
)

// Dependency is a single prerequisite deployment that must exist before a
// kind's own scenario is applied.
type Dependency struct {
	// KindSlug is the lowercase kind directory name of the dependency
	// (e.g. "kubernetesgatewayapicrds").
	KindSlug string

	// ManifestPath is the absolute path to the KRM manifest deployed for it.
	ManifestPath string
}

// DependencyState tracks a deployed dependency so it can be torn down later.
type DependencyState struct {
	Dependency Dependency

	// Engine is the engine the dependency deployed on (see dependencyEngine):
	// "pulumi", or "terraform" for the HCL lane running TerraformBinary.
	Engine string

	ModuleDir string

	// StackName labels the deploy on both engines; on Pulumi it is the stack.
	StackName    string
	BackendURL   string
	IacInputPath string

	// WorkDir is the HCL arm's disposable copy of the module, holding the
	// dependency's local state. It outlives a failed destroy on purpose: it is
	// then the only record of what is still live.
	WorkDir          string
	terraformOpts    *tt.Options
	terraformCleanup func()
	t                testing.TB

	// prepareDestroy, when the dependency's harness implements
	// provider.DependencyTeardownPreparer, removes what the cloud left holding
	// this fixture before each destroy attempt (see TeardownDependencies).
	prepareDestroy func() error

	// ManifestName is the metadata.name of the deployed manifest. It keys this
	// instance's outputs in DependencyOutputs so a reference can address one
	// specific instance when an install profile deploys several of the same kind.
	ManifestName string

	// Outputs are the dependency's captured outputs. They are used both to
	// verify the dependency and to resolve the dependent kind's value_from
	// references (see ResolveManifestRefs).
	Outputs map[string]interface{}

	// Referable is what a dependent's value_from reference reads from this
	// instance: its outputs, plus the spec and metadata of the manifest it
	// deployed from (ReferableValues).
	Referable map[string]interface{}
}

// tracked reports whether the deploy may have created resources that teardown
// must destroy -- true as soon as either engine started, even if the apply or
// the verification afterwards failed.
func (s DependencyState) tracked() bool {
	return s.StackName != "" || s.WorkDir != ""
}

// scenarioPrerequisitesAnnotation is the manifest annotation through which a
// scenario declares prerequisites BEYOND the kind's registry graph.
// The registry's `kind_meta.prerequisites` stays the honest statement of what
// the kind REQUIRES to deploy at all; this annotation is how one scenario says
// what it additionally COMPOSES -- optional references (a folded capacity
// provider's auto-scaling group, a subnet's route-table attachment) that only
// that scenario exercises. Without it, live-testing an optional composition
// would force a false prerequisite onto every consumer of the kind.
//
// The value is a comma-separated list where each entry is either:
//   - a registered kind name (e.g. "AwsSubnet,AwsAutoScalingGroup") --
//     installed through the kind's standard install profile
//     (prerequisite.yaml, else its minimal scenario), expanded through its
//     own prerequisite edges so naming the deepest kind of a chain is
//     enough, and skipped if the chain already deploys that kind; or
//   - a repo-relative manifest path (recognized by containing a "/") --
//     deployed as an EXTRA INSTANCE of whatever kind the manifest declares,
//     for scenarios that need more instances than the standard profiles
//     provide (e.g. a virtual-network peering's remote network). Path
//     entries deploy after the kind-driven chain, each preceded by any of
//     its own transitive prerequisites not already deployed, and never
//     substitute for the kind's install profile.
//
// All fixtures join the same transitive reference resolution, and teardown
// runs in reverse across the merged chain.
const scenarioPrerequisitesAnnotation = "planton.dev/e2e-prerequisites"

// ScenarioPrerequisiteInstallManifestAnnotation lets a scenario SUBSTITUTE the
// install profile of a kind in its prerequisite chain: for this scenario, the
// named kind installs from the named manifest instead of the consumer-scoped
// override or the kind's published profile. The value is a comma-separated
// list of `<Kind>=<repo-relative manifest path>` entries.
//
// This is a different thing from a manifest-path entry in e2e-prerequisites:
// that one is an EXTRA INSTANCE (it never marks the kind as scheduled), so a
// scenario could add a second copy of a kind but never say "install this kind
// DIFFERENTLY here". Real clusters need exactly that: a lane cluster can
// need a prerequisite in a shape its consumer-wide profile does not describe
// (a profile that creates and owns a namespace that, on this cluster, is
// someone else's), and no consumer-wide profile can express a per-lane
// truth. The substitute takes the kind's slot in the graph (its own edges
// expand normally; its e2e-prerequisites annotation is read like any install
// manifest's); the kind's other consumers are untouched.
const ScenarioPrerequisiteInstallManifestAnnotation = "planton.dev/e2e-prerequisite-install-manifest"

// ScenarioResidentPrerequisitesAnnotation lets a scenario declare that a kind
// in its prerequisite chain is ALREADY PRESENT on the lane cluster and must
// be neither deployed nor torn down: the kind is pruned from the graph (and
// its own edges with it, unless another prerequisite reaches them). The
// value is a comma-separated list of kind names.
//
// A resident is also any account-level object a scenario's fixtures name by a
// literal id because it must be real (a publicly delegated DNS zone a
// verification record has to live in): the kind's install profile would make
// a throwaway one the fixture never reads.
//
// On Kubernetes, a resident is a property of a real cluster, never of a harness-owned one:
// the batch EKS cluster carried its own load-balancer controller, the GKE
// management cluster carries cert-manager and CloudNativePG from the Planton
// operator. Deploying a second copy beside a resident is exactly the
// collision the singleton kinds forbid. The declaration is a promise the
// scenario makes about the cluster it targets; the runner cannot verify it,
// so a scenario that declares residents must also pin itself to a
// real-cluster profile (the provider entrypoints enforce this — nothing is
// resident on a cluster the harness creates), and a false promise fails at
// deploy with the missing resident's own error.
const ScenarioResidentPrerequisitesAnnotation = "planton.dev/e2e-resident-prerequisites"

// teardownAttemptsAnnotation lets a prerequisite's install manifest raise the
// destroy retry budget for ITS OWN teardown above the global default. It
// exists for producer-side releases that are measured in TENS OF MINUTES —
// longer than the deliberately tight dependencyDestroyAttempts default, but
// still far from the hours-class releases the E2E coverage policy excludes
// from live runs entirely. First user: the Cloud SQL chains' service
// networking connection — deleting a private-IP instance releases the
// producer's hold on the connection well after the ~6-minute default budget
// (live-measured >9m in 2026-08; the annotation sizes the wait to the
// documented producer, exactly where the next fixture author reads it).
// The value is the TOTAL number of destroy attempts, spaced by
// dependencyDestroyBackoff.
const teardownAttemptsAnnotation = "planton.dev/e2e-teardown-attempts"

// ResolveDependencies returns the ordered, deduplicated list of prerequisite
// deployments a kind needs before its own scenario is applied. Dependencies
// come from three sources, merged and expanded transitively in deploy-first order:
//
//  1. The kind's CatalogKindMeta.prerequisites graph in the proto
//     registry: declaring `prerequisites: [X]` on a kind is enough for the
//     harness to install X first, with no per-kind wiring.
//  2. The scenario manifest's `planton.dev/e2e-prerequisites` annotation, for
//     compositions that are optional on the kind and therefore must not be
//     registry prerequisites (see scenarioPrerequisitesAnnotation). Kind-name
//     entries join the graph; manifest-path entries deploy as extra instances
//     AFTER it, each preceded by its own not-yet-scheduled prerequisites.
//  3. The same annotation on each prerequisite's OWN install manifest: an
//     install profile that composes fixtures of other kinds (e.g. the
//     zip-backed Lambda scenario referencing the S3 object-set fixture)
//     declares them there, and the harness orders those fixtures BEFORE the
//     declaring kind so its value_from references resolve. Without this, a
//     dependency whose install manifest references sibling fixtures would
//     deploy before them and fail.
//
// Teardown runs in reverse, so the most foundational dependency is removed last.
//
// The install manifest for each prerequisite is, in order of preference:
//   - <dep>/v1/e2e/prerequisite.yaml      (the dependency's published install profile)
//   - <dep>/v1/e2e/scenarios/minimal.yaml (fallback to its minimal scenario)
//
// An install profile may carry MULTIPLE `---`-separated documents of the kind
// when real topologies require more than one instance -- e.g. a load balancer
// needs two subnets in different availability zones, so the subnet profile
// publishes a two-AZ pair. Each document deploys as its own stack and its
// outputs are captured under its own manifest name.
func ResolveDependencies(repoRoot, kindProvider, kindDir, scenarioManifestPath string) ([]Dependency, error) {
	kind := catalogkindreflect.KindFromString(kindDir)
	if kind == catalogkind.CatalogKind_unspecified {
		// Not a registered kind (or an alias mismatch); no prerequisites.
		return nil, nil
	}

	// Copy before appending: Prerequisites returns the registry's own slice.
	roots := append([]catalogkind.CatalogKind{}, catalogkindreflect.Prerequisites(kind)...)

	declaredKinds, declaredPaths, err := scenarioDeclaredPrerequisites(scenarioManifestPath)
	if err != nil {
		return nil, err
	}
	for _, d := range declaredKinds {
		if d == kind {
			return nil, errors.Errorf("scenario %s declares its own kind %s as an E2E prerequisite", scenarioManifestPath, kindDir)
		}
		roots = append(roots, d)
	}

	substitutes, err := scenarioInstallManifestSubstitutes(repoRoot, scenarioManifestPath)
	if err != nil {
		return nil, err
	}
	residents, err := scenarioResidentPrerequisites(scenarioManifestPath)
	if err != nil {
		return nil, err
	}
	for _, r := range residents {
		if r == kind {
			return nil, errors.Errorf("scenario %s declares its own kind %s as resident (the kind under test is what the scenario deploys)", scenarioManifestPath, kindDir)
		}
		if _, substituted := substitutes[r]; substituted {
			return nil, errors.Errorf("scenario %s declares %s both resident (%s) and installed from a substitute manifest (%s) — a kind is either already on the cluster or installed here, not both", scenarioManifestPath, r.String(), ScenarioResidentPrerequisitesAnnotation, ScenarioPrerequisiteInstallManifestAnnotation)
		}
	}

	resolver := &chainResolver{
		repoRoot:     repoRoot,
		kindProvider: kindProvider,
		kindDir:      kindDir,
		substitutes:  substitutes,
	}

	// Residents are pre-marked visited: the graph walk skips a visited kind
	// and never returns it, which prunes the resident AND stops the walk
	// from descending into its edges through it — exactly "already there".
	visited := make(map[catalogkind.CatalogKind]bool)
	for _, r := range residents {
		visited[r] = true
	}
	prereqs, err := resolver.expandPrerequisiteGraph(roots, visited)
	if err != nil {
		return nil, err
	}

	var deps []Dependency
	for _, p := range prereqs {
		slug := strings.ToLower(p.String())
		manifestPath, err := resolver.prerequisiteManifestPath(slug)
		if err != nil {
			return nil, err
		}
		deps = append(deps, Dependency{
			KindSlug:     slug,
			ManifestPath: manifestPath,
		})
	}

	// Manifest-path entries deploy after the kind-driven chain, in listed
	// order. Each is an EXTRA INSTANCE of its declared kind: it never marks
	// the kind as scheduled (it is not a substitute for the kind's install
	// profile), but its own transitive prerequisites join the chain first if
	// the graph has not already scheduled them.
	for _, entry := range declaredPaths {
		full := filepath.Join(repoRoot, entry)
		if !pathExists(full) {
			return nil, errors.Errorf("%s annotation entry %q: manifest not found at %s", scenarioPrerequisitesAnnotation, entry, full)
		}
		slug, err := manifestKindSlug(full)
		if err != nil {
			return nil, errors.Wrapf(err, "%s annotation entry %q", scenarioPrerequisitesAnnotation, entry)
		}
		// An "extra instance" is only meaningful when it is a DIFFERENT
		// manifest. When an annotation names the same file the kind-driven
		// chain already resolved (the typical slip: annotating the
		// consumer-scoped override of a registry prerequisite), the
		// duplicate deploys the same stack twice and breaks teardown -- the
		// second destroy finds no stack (live-caught 2026-08-26 on a DLM
		// role fixture; the Terraform path masks it because destroying an
		// empty state succeeds). Skip the duplicate instead.
		if slices.ContainsFunc(deps, func(d Dependency) bool { return d.ManifestPath == full }) {
			continue
		}
		entryKind := catalogkindreflect.KindFromString(slug)
		pre, err := resolver.expandPrerequisiteGraph(catalogkindreflect.Prerequisites(entryKind), visited)
		if err != nil {
			return nil, err
		}
		for _, p := range pre {
			pSlug := strings.ToLower(p.String())
			manifestPath, err := resolver.prerequisiteManifestPath(pSlug)
			if err != nil {
				return nil, err
			}
			deps = append(deps, Dependency{KindSlug: pSlug, ManifestPath: manifestPath})
		}
		deps = append(deps, Dependency{KindSlug: slug, ManifestPath: full})
	}
	return deps, nil
}

// chainResolver carries one scenario's view of the prerequisite chain: whose
// consumer scope the install profiles are read in, and which kinds this
// scenario installs from a substitute manifest instead. Residents never reach
// it — they are pruned before the walk by pre-marking them visited.
type chainResolver struct {
	repoRoot     string
	kindProvider string
	kindDir      string

	// substitutes maps a kind to the absolute manifest path this scenario
	// installs it from (ScenarioPrerequisiteInstallManifestAnnotation).
	substitutes map[catalogkind.CatalogKind]string
}

// expandPrerequisiteGraph topologically orders the root prerequisites plus
// everything they transitively require, deduplicated, deploy-first. Each
// kind's edges come from two sources: its registry prerequisites (the honest
// statement of what it needs to deploy at all) and the e2e-prerequisites
// annotation on its own install manifest (the fixtures that manifest's
// value_from references compose -- see ResolveDependencies point 3). Cycles
// across either edge source indicate a modeling mistake and fail loudly.
//
// visited carries kinds already scheduled by an earlier expansion (they are
// skipped, and newly visited kinds are added to it), so a scenario's
// manifest-path entries can extend one chain without re-deploying fixtures
// the graph already ordered. Only NEWLY visited kinds are returned.
func (r *chainResolver) expandPrerequisiteGraph(roots []catalogkind.CatalogKind, visited map[catalogkind.CatalogKind]bool) ([]catalogkind.CatalogKind, error) {
	var result []catalogkind.CatalogKind
	if visited == nil {
		visited = make(map[catalogkind.CatalogKind]bool)
	}
	inStack := make(map[catalogkind.CatalogKind]bool)

	var visit func(k catalogkind.CatalogKind) error
	visit = func(k catalogkind.CatalogKind) error {
		if inStack[k] {
			return errors.Errorf("prerequisite cycle detected at %s while resolving dependencies for %s", k.String(), r.kindDir)
		}
		if visited[k] {
			return nil
		}
		inStack[k] = true

		edges := append([]catalogkind.CatalogKind{}, catalogkindreflect.Prerequisites(k)...)
		manifestDeclared, err := r.installManifestPrerequisites(k)
		if err != nil {
			return err
		}
		edges = append(edges, manifestDeclared...)

		for _, e := range edges {
			if err := visit(e); err != nil {
				return err
			}
		}

		inStack[k] = false
		visited[k] = true
		result = append(result, k)
		return nil
	}

	for _, r := range roots {
		if err := visit(r); err != nil {
			return nil, err
		}
	}
	return result, nil
}

// installManifestPrerequisites reads the e2e-prerequisites annotation from a
// prerequisite kind's install manifest (every document of a multi-document
// profile), returning the extra kinds that must deploy before it. A kind with
// no install manifest contributes no edges here -- the missing manifest fails
// loudly later, when the dependency list is materialized, keeping that the
// single authoritative error. A manifest that cannot be parsed also
// contributes no edges: deploying it will fail with the real parse error, so
// swallowing it here never hides a failure. An annotation naming an unknown
// kind, however, errors immediately -- silently skipping it would deploy the
// manifest without a fixture it relies on.
func (r *chainResolver) installManifestPrerequisites(k catalogkind.CatalogKind) ([]catalogkind.CatalogKind, error) {
	slug := strings.ToLower(k.String())
	// The consumer scoping matters here too: annotations are read from the
	// manifest that will actually deploy, which may be a consumer-scoped
	// override (or the scenario's substitute) rather than the kind's
	// published profile.
	manifestPath, err := r.prerequisiteManifestPath(slug)
	if err != nil {
		return nil, nil
	}

	docPaths, err := splitManifestDocuments(manifestPath)
	if err != nil {
		return nil, errors.Wrapf(err, "splitting install profile for prerequisite %q", slug)
	}

	var kinds []catalogkind.CatalogKind
	seen := make(map[catalogkind.CatalogKind]bool)
	for _, docPath := range docPaths {
		raw, err := manifestAnnotation(docPath, scenarioPrerequisitesAnnotation)
		if err != nil {
			// Unparseable document: its deploy will surface the real error.
			continue
		}
		if raw == "" {
			continue
		}
		for _, token := range strings.Split(raw, ",") {
			token = strings.TrimSpace(token)
			if token == "" {
				continue
			}
			if strings.Contains(token, "/") {
				// Manifest-path entries are scenario-scoped extra instances;
				// an install manifest's edges must be kind names so the graph
				// can dedup them against the rest of the chain.
				return nil, errors.Errorf("install manifest %s declares manifest-path entry %q in the %s annotation; install-manifest edges must be kind names (path entries are only valid on scenario manifests)", manifestPath, token, scenarioPrerequisitesAnnotation)
			}
			declared := catalogkindreflect.KindFromString(token)
			if declared == catalogkind.CatalogKind_unspecified {
				return nil, errors.Errorf("install manifest %s declares unknown kind %q in the %s annotation", manifestPath, token, scenarioPrerequisitesAnnotation)
			}
			if declared == k || seen[declared] {
				continue
			}
			seen[declared] = true
			kinds = append(kinds, declared)
		}
	}
	return kinds, nil
}

// prerequisiteManifestPath returns the manifest used to install a prerequisite,
// in order of preference (e2e assets live at each kind's root):
//   - the scenario's substitute for the kind
//     (ScenarioPrerequisiteInstallManifestAnnotation) — a per-scenario truth
//     about the lane cluster, above every consumer-wide profile;
//   - <consumer>/e2e/prerequisites/<dep>.yaml — a consumer-scoped
//     override, for when the same prerequisite kind needs a different install
//     shape for different consumers (e.g. GcpGlobalAddress as an EXTERNAL VIP
//     for a forwarding rule vs an INTERNAL VPC_PEERING range for a service
//     networking connection);
//   - <dep>/e2e/prerequisite.yaml — the dependency's published install profile;
//   - <dep>/e2e/scenarios/minimal.yaml — fallback to its minimal scenario.
//
// Errors if none exist, so a missing install profile fails loudly rather than
// silently skipping a required dependency.
func (r *chainResolver) prerequisiteManifestPath(slug string) (string, error) {
	if substitute, ok := r.substitutes[catalogkindreflect.KindFromString(slug)]; ok {
		return substitute, nil
	}
	return prerequisiteManifestPath(r.repoRoot, r.kindProvider, r.kindDir, slug)
}

// prerequisiteManifestPath is the consumer-scoped lookup behind
// chainResolver.prerequisiteManifestPath: the consumer's override, else the
// dependency's published profile, else its minimal scenario.
func prerequisiteManifestPath(repoRoot, kindProvider, consumer, slug string) (string, error) {
	if consumer != "" {
		if _, err := catalogkindreflect.KindVersionDir(consumer); err != nil {
			return "", err
		}
		consumerPrereq := filepath.Join(repoRoot, "catalog", kindProvider, consumer, "e2e", "prerequisites", slug+".yaml")
		if pathExists(consumerPrereq) {
			return consumerPrereq, nil
		}
	}
	if _, err := catalogkindreflect.KindVersionDir(slug); err != nil {
		return "", err
	}
	// The published profiles live under the DEPENDENCY's provider, which may
	// not be the consumer's: an Auth0 verification's DNS record is a
	// Cloudflare kind.
	depProvider, err := kindProviderDir(slug)
	if err != nil {
		return "", err
	}
	base := filepath.Join(repoRoot, "catalog", depProvider, slug, "e2e")
	prereq := filepath.Join(base, "prerequisite.yaml")
	if pathExists(prereq) {
		return prereq, nil
	}
	minimal := filepath.Join(base, "scenarios", "minimal.yaml")
	if pathExists(minimal) {
		return minimal, nil
	}
	return "", errors.Errorf("no install manifest for prerequisite %q (consumer %q): expected %s or %s (or a consumer-scoped prerequisites/%s.yaml)", slug, consumer, prereq, minimal, slug)
}

// DeployDependencies resolves and deploys all prerequisite deployments for a
// kind in order, each on its own kind's engine (see dependencyEngine).
// scenarioManifestPath (optional, "" to skip) lets the scenario under test add
// composed-but-optional prerequisites via its annotation. t is the lane's test,
// which the HCL arm's Terratest calls run under. Returns the deployed states
// (needed for teardown) and any error. On the first failure it stops and
// returns whatever was already deployed so the caller can tear it down.
func DeployDependencies(ctx context.Context, t testing.TB, repoRoot, kindProvider, kindDir, scenarioManifestPath, backendURL, runID string, clock time.Time, harness provider.Harness) ([]DependencyState, error) {
	deps, err := ResolveDependencies(repoRoot, kindProvider, kindDir, scenarioManifestPath)
	if err != nil {
		return nil, err
	}
	if len(deps) == 0 {
		return nil, nil
	}

	lanef(t, "  [deps] Deploying %d dependencies for %s", len(deps), kindDir)

	// accumulated holds each deployed prerequisite's outputs keyed by kind and
	// manifest name. A later prerequisite that references an earlier one (e.g. an
	// AwsSubnet's vpc_id -> the AwsVpc it sits in) has its value_from refs resolved
	// against this map before it deploys -- the same resolution RunKindTest
	// applies to the kind under test, extended transitively across the
	// prerequisite chain so deep compositions (VPC -> Subnet -> NatGateway) can be
	// tested standalone.
	accumulated := make(DependencyOutputs, len(deps))

	var deployed []DependencyState
	for _, dep := range deps {
		docPaths, err := splitManifestDocuments(dep.ManifestPath)
		if err != nil {
			return deployed, errors.Wrapf(err, "failed to split install profile for dependency %q", dep.KindSlug)
		}
		for docIndex, docPath := range docPaths {
			docDep := Dependency{KindSlug: dep.KindSlug, ManifestPath: docPath}

			// Prerequisites redeploy for every engine run AND for every scenario,
			// so their manifests get the same per-run unique-id expansion as the
			// scenario under test (same tokens, same values — a dependent's
			// token-suffixed reference lines up with the prerequisite it points
			// at) plus the scenario slug, so reservation-window identifiers can
			// be scenario-unique (see ScenarioToken).
			expandedManifestPath, err := ExpandManifestTokens(docDep.ManifestPath, runID, ScenarioSlug(scenarioManifestPath), clock)
			if err != nil {
				return deployed, errors.Wrapf(err, "failed to expand manifest tokens for dependency %q", dep.KindSlug)
			}
			docDep.ManifestPath = expandedManifestPath

			resolvedManifestPath, err := ResolveManifestRefs(docDep.ManifestPath, accumulated)
			if err != nil {
				return deployed, errors.Wrapf(err, "failed to resolve references for dependency %q", dep.KindSlug)
			}
			docDep.ManifestPath = resolvedManifestPath

			state, err := deployDependency(ctx, t, repoRoot, kindProvider, docDep, backendURL, runID, harness, docIndex, accumulated)
			attachTeardownPreparer(ctx, &state, kindProvider, harness)
			if err == nil {
				state.Referable, err = ReferableValues(state.Outputs, docDep.ManifestPath)
				err = errors.Wrapf(err, "failed to read what dependents can reference from dependency %q", dep.KindSlug)
			}
			if state.tracked() {
				deployed = append(deployed, state)
			}
			if err != nil {
				return deployed, err
			}

			kind := catalogkindreflect.KindFromString(dep.KindSlug)
			if accumulated[kind] == nil {
				accumulated[kind] = make(map[string]map[string]interface{})
			}
			accumulated[kind][state.ManifestName] = state.Referable
		}
	}
	return deployed, nil
}

// attachTeardownPreparer gives a deployed dependency its harness's teardown
// preparation, when that harness has one (provider.DependencyTeardownPreparer),
// with the outputs the deploy captured (none when the deploy failed first).
func attachTeardownPreparer(ctx context.Context, state *DependencyState, kindProvider string, kindHarness provider.Harness) {
	depHarness, _, err := dependencyHarness(kindProvider, state.Dependency.KindSlug, kindHarness)
	if err != nil {
		return
	}
	preparer, ok := depHarness.(provider.DependencyTeardownPreparer)
	if !ok {
		return
	}
	slug, outputs := state.Dependency.KindSlug, state.Outputs
	state.prepareDestroy = func() error {
		return preparer.PrepareDependencyDestroy(ctx, slug, outputs)
	}
}

// dependencyEngine picks the engine a prerequisite deploys on, whatever engine
// the lane under test runs: Pulumi when the kind has a Pulumi module (every
// kind that declares no engines, so those chains are unchanged), otherwise the
// HCL lane. The HCL arm runs TerraformBinary, so a kind that declares OpenTofu
// alone is refused under PLANTON_E2E_TF_BINARY=terraform exactly as its own
// lane is.
func dependencyEngine(slug string) (string, error) {
	allowed, err := provisioner.Allowed(catalogkindreflect.KindFromString(slug))
	if err != nil {
		return "", errors.Wrapf(err, "reading the engines dependency %q runs on", slug)
	}
	if slices.Contains(allowed, provisioner.ProvisionerTypePulumi) {
		return "pulumi", nil
	}
	if err := requireLaneEngine(slug, "terraform"); err != nil {
		return "", errors.Wrapf(err, "dependency %q", slug)
	}
	return "terraform", nil
}

// deployDependency deploys one prerequisite on its kind's engine (see
// dependencyEngine), from its own provider's catalog, captures its outputs, and
// has its own provider's harness verify it (see dependencyHarness). docIndex
// disambiguates the deploy label when an install profile deploys several
// instances of the same kind.
func deployDependency(ctx context.Context, t testing.TB, repoRoot, kindProvider string, dep Dependency, backendURL, runID string, harness provider.Harness, docIndex int, deployedBefore DependencyOutputs) (DependencyState, error) {
	if _, err := catalogkindreflect.KindVersionDir(dep.KindSlug); err != nil {
		return DependencyState{}, err
	}
	depHarness, depProvider, err := dependencyHarness(kindProvider, dep.KindSlug, harness)
	if err != nil {
		return DependencyState{}, err
	}
	engine, err := dependencyEngine(dep.KindSlug)
	if err != nil {
		return DependencyState{}, err
	}
	moduleSubdir := "pulumi"
	if engine == "terraform" {
		moduleSubdir = "tf"
	}
	moduleDir := filepath.Join(repoRoot, "catalog", depProvider, dep.KindSlug, "iac", moduleSubdir)
	if !pathExists(moduleDir) {
		return DependencyState{}, errors.Errorf("dependency %q %s module not found at %s", dep.KindSlug, moduleSubdir, moduleDir)
	}

	manifestName, err := manifestMetadataName(dep.ManifestPath)
	if err != nil {
		return DependencyState{}, errors.Wrapf(err, "failed to read manifest name for dependency %q", dep.KindSlug)
	}

	// The stack label carries the MANIFEST name, not just the kind slug: a
	// scenario may chain several extra-instance fixtures of one kind (e.g. a
	// meshed client and backend, both KubernetesDeployment), and kind-only
	// labels would make the second fixture's `pulumi up` land on the first
	// fixture's stack — silently REPLACING it instead of adding an instance.
	stackLabel := "dep-" + dep.KindSlug + "-" + manifestName
	if docIndex > 0 {
		stackLabel = fmt.Sprintf("%s-%d", stackLabel, docIndex)
	}
	// Truncation must preserve UNIQUENESS: a plain head-truncate erases
	// exactly the parts that disambiguate (the manifest-name tail and the
	// run-id suffix), so two same-kind dependencies with long names collapse
	// onto ONE stack -- the second `up` silently REPLACES the first fixture,
	// and teardown destroys the shared stack once then fails "no stack
	// named" on the other (live-caught on a two-database Firestore chain
	// whose kind slug alone is 20 characters). boundStackName keeps a
	// readable head and replaces the tail with a stable hash of the full
	// name, so up and destroy always agree and distinct labels stay
	// distinct.
	stackName := boundStackName(GenerateStackName(stackLabel, runID))

	lanef(t, "  [deps] Deploying dependency %s (%s) on %s...", dep.KindSlug, manifestName, engine)
	start := time.Now()

	var state DependencyState
	if engine == "terraform" {
		state, err = deployTofuDependency(t, moduleDir, dep, stackName, manifestName)
	} else {
		state, err = deployPulumiDependency(moduleDir, dep, stackName, backendURL, manifestName)
	}
	// The lane's test handle travels with the state, so the teardown's
	// progress lines land in the lane's own log (see lanef).
	state.t = t
	if err != nil {
		return state, err
	}

	// A prerequisite is verified like the scenario it stands in front of:
	// with the prerequisites deployed before it, so a verifier that proves
	// the resource through what it composes with (a SandboxConfig through
	// the control plane's API) can reach them.
	verifyCtx := verifyContext(ctx, dep.ManifestPath, deployedBefore)
	if err := depHarness.VerifyDeployed(verifyCtx, dep.KindSlug, state.Outputs); err != nil {
		return state, errors.Wrapf(err, "dependency %q deployed but verification failed", dep.KindSlug)
	}

	lanef(t, "  [deps] Dependency %s deployed and verified in %s", dep.KindSlug, time.Since(start).Round(time.Second))
	return state, nil
}

// deployPulumiDependency runs `pulumi up` on the dependency's Pulumi module and
// captures its outputs, so its verifier can confirm it (cloud verifiers need
// the resource id) and the dependent's value_from refs can resolve against them.
func deployPulumiDependency(moduleDir string, dep Dependency, stackName, backendURL, manifestName string) (DependencyState, error) {
	// Dependencies deploy with the harness's default posture (ambient
	// credentials, empty provider block) -- the provider-config fixture is
	// the kind under test's, never its prerequisites'.
	iacInputPath, err := BuildIacInput(dep.ManifestPath, nil)
	if err != nil {
		return DependencyState{}, errors.Wrapf(err, "failed to build IaC input for dependency %q", dep.KindSlug)
	}

	// The state is tracked from before the deploy, as the Terraform path's
	// is: a failed `pulumi up` may still have created resources (a VPN
	// connection's tunnels before its refused BGP peer), and teardown must
	// destroy them.
	state := DependencyState{
		Dependency:   dep,
		Engine:       "pulumi",
		ModuleDir:    moduleDir,
		StackName:    stackName,
		BackendURL:   backendURL,
		IacInputPath: iacInputPath,
		ManifestName: manifestName,
	}
	if _, err := PulumiDeploy(moduleDir, stackName, backendURL, iacInputPath); err != nil {
		return state, errors.Wrapf(err, "failed to deploy dependency %q%s", dep.KindSlug, leftoverFixtureHint(err))
	}

	outputsJSON, err := PulumiOutputs(moduleDir, stackName, backendURL)
	if err != nil {
		return state, errors.Wrapf(err, "failed to read outputs for dependency %q", dep.KindSlug)
	}
	depOutputs, err := parsePulumiOutputs(outputsJSON)
	if err != nil {
		return state, errors.Wrapf(err, "failed to parse outputs for dependency %q", dep.KindSlug)
	}
	state.Outputs = depOutputs
	return state, nil
}

// deployTofuDependency applies the dependency's HCL module in its own
// disposable working copy, with state in that copy's local backend -- the same
// preparation the kind under test gets (PrepareWorkDir,
// BuildTerraformInput), with the harness's default posture. A prerequisite
// deploys fresh for every scenario, so no state is shared across scenarios.
// The state is tracked from before the apply: a failed apply may still have
// created resources, and teardown must destroy them.
func deployTofuDependency(t testing.TB, moduleDir string, dep Dependency, stackName, manifestName string) (DependencyState, error) {
	workDir, cleanup, err := PrepareWorkDir(moduleDir)
	if err != nil {
		return DependencyState{}, errors.Wrapf(err, "failed to prepare a working copy for dependency %q", dep.KindSlug)
	}
	input, err := BuildTerraformInput(dep.ManifestPath, workDir, nil)
	if err != nil {
		cleanup()
		return DependencyState{}, errors.Wrapf(err, "failed to build terraform input for dependency %q", dep.KindSlug)
	}
	opts := BuildTerratestOptions(t, workDir, input.TfvarsPath, input.EnvVars)

	state := DependencyState{
		Dependency:       dep,
		Engine:           "terraform",
		ModuleDir:        moduleDir,
		StackName:        stackName,
		WorkDir:          workDir,
		ManifestName:     manifestName,
		terraformOpts:    opts,
		terraformCleanup: cleanup,
		t:                t,
	}
	if _, err := terraformDeployFn(t, opts); err != nil {
		return state, errors.Wrapf(err, "failed to deploy dependency %q%s", dep.KindSlug, leftoverFixtureHint(err))
	}
	outputs, err := terraformOutputsFn(t, opts)
	if err != nil {
		return state, errors.Wrapf(err, "failed to read outputs for dependency %q", dep.KindSlug)
	}
	state.Outputs = outputs
	return state, nil
}

// pulumiDestroyFn / pulumiRemoveStackFn and the terraform*Fn trio are seams
// over the engine wrappers so deploy and teardown can be unit-tested without a
// live backend or cloud. Production code never overrides them.
var (
	pulumiDestroyFn     = PulumiDestroy
	pulumiRemoveStackFn = PulumiRemoveStack
	terraformDeployFn   = TerraformDeploy
	terraformOutputsFn  = TerraformOutputs
	terraformDestroyFn  = TerraformDestroy
)

// Dependency destroys retry because some producer-side cleanups are
// asynchronous: deleting a Cloud SQL instance completes minutes before the
// service producer releases its hold on the service networking connection,
// and until then the connection destroy fails with "Producer services are
// still using this connection". Skipping past that failure is worse than an
// orphan: the framework would then force-delete the VPC, stranding a
// producer-side connection record that poisons the NEXT scenario's
// same-named prerequisite chain (its connection create silently attaches to
// the stale record and no peering ever materializes).
//
// The budget is deliberately bounded at ~6 minutes: async releases that GCP
// documents in HOURS (e.g. the serverless address reservation a direct-VPC
// Cloud Run service leaves in its subnetwork for 1-2 hours after deletion)
// can never be covered by retrying, and scenarios whose teardown depends on
// such a release must be excluded from live E2E instead (see the E2E
// coverage policy).
const dependencyDestroyAttempts = 6

// dependencyDestroyBackoff is a variable (not a const) purely so teardown
// unit tests can zero it; production code never changes it.
var dependencyDestroyBackoff = 60 * time.Second

// TeardownDependencies destroys deployed dependencies in reverse order and
// returns the aggregated failures. Each destroy retries with backoff (see
// dependencyDestroyAttempts) before being declared failed. Teardown is
// best-effort in the sense that one dependency's failure never stops the
// remaining teardowns (stopping early would leak everything deployed before
// it) -- but every failure is collected and returned so the caller FAILS the
// run. A destroy that cannot run (for example because the ephemeral backend
// state disappeared before teardown) means real provider resources may still
// exist; reporting success would leave them leaking silently, invisible
// until someone audits the account.
func TeardownDependencies(deployed []DependencyState) error {
	var failures []error
	for i := len(deployed) - 1; i >= 0; i-- {
		dep := deployed[i]
		attempts := teardownAttempts(dep.Dependency.ManifestPath)
		lanef(dep.t, "  [deps] Destroying dependency %s...", dep.Dependency.KindSlug)

		var destroyErr error
		for attempt := 1; attempt <= attempts; attempt++ {
			if dep.prepareDestroy != nil {
				if err := dep.prepareDestroy(); err != nil {
					lanef(dep.t, "  [deps] preparing dependency %s for destroy: %v", dep.Dependency.KindSlug, err)
				}
			}
			if dep.Engine == "terraform" {
				_, destroyErr = terraformDestroyFn(dep.t, dep.terraformOpts)
			} else {
				_, destroyErr = pulumiDestroyFn(dep.ModuleDir, dep.StackName, dep.BackendURL, dep.IacInputPath)
			}
			if destroyErr == nil {
				break
			}
			if attempt < attempts {
				lanef(dep.t, "  [deps] dependency %s destroy attempt %d/%d failed (waiting %s): %v",
					dep.Dependency.KindSlug, attempt, attempts, dependencyDestroyBackoff, destroyErr)
				time.Sleep(dependencyDestroyBackoff)
			}
		}
		if destroyErr != nil {
			if dep.Engine == "terraform" {
				failures = append(failures, errors.Wrapf(destroyErr, "dependency %s destroy failed after %d attempts; its state is kept in %s", dep.Dependency.KindSlug, attempts, dep.WorkDir))
			} else {
				failures = append(failures, errors.Wrapf(destroyErr, "dependency %s (stack %s) destroy failed after %d attempts", dep.Dependency.KindSlug, dep.StackName, attempts))
			}
			continue
		}
		if dep.Engine == "terraform" {
			if dep.terraformCleanup != nil {
				dep.terraformCleanup()
			}
			continue
		}
		if err := pulumiRemoveStackFn(dep.ModuleDir, dep.StackName, dep.BackendURL); err != nil {
			failures = append(failures, errors.Wrapf(err, "dependency %s (stack %s) stack removal failed", dep.Dependency.KindSlug, dep.StackName))
		}
	}
	return stderrors.Join(failures...)
}

// teardownAttempts resolves a dependency's destroy retry budget: the
// teardownAttemptsAnnotation on its install manifest when present and valid,
// else the global default. A malformed value falls back to the default
// rather than failing teardown — the annotation only ever WIDENS a retry
// window, and teardown must run regardless.
func teardownAttempts(manifestPath string) int {
	if manifestPath == "" {
		return dependencyDestroyAttempts
	}
	raw, err := manifestAnnotation(manifestPath, teardownAttemptsAnnotation)
	if err != nil || raw == "" {
		return dependencyDestroyAttempts
	}
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n < 1 {
		fmt.Printf("  [deps] ignoring invalid %s=%q on %s (using default %d)\n",
			teardownAttemptsAnnotation, raw, manifestPath, dependencyDestroyAttempts)
		return dependencyDestroyAttempts
	}
	return n
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// splitManifestDocuments splits a `---`-separated multi-document YAML file into
// one temp file per document, so each instance in a multi-instance install
// profile deploys as its own stack. A single-document file passes through
// untouched (the common case pays no temp-file cost). Empty documents (e.g. a
// leading separator or trailing whitespace) are skipped.
func splitManifestDocuments(manifestPath string) ([]string, error) {
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to read install profile %s", manifestPath)
	}

	var docs []string
	var current []string
	flush := func() {
		doc := strings.TrimSpace(strings.Join(current, "\n"))
		if doc != "" {
			docs = append(docs, strings.Join(current, "\n"))
		}
		current = nil
	}
	for _, line := range strings.Split(string(raw), "\n") {
		// A document separator is a line whose content is exactly "---"
		// (trailing whitespace tolerated); "--- something" would be YAML content.
		if strings.TrimRight(line, " \t") == "---" {
			flush()
			continue
		}
		current = append(current, line)
	}
	flush()

	if len(docs) <= 1 {
		return []string{manifestPath}, nil
	}

	paths := make([]string, 0, len(docs))
	for _, doc := range docs {
		tmpFile, err := os.CreateTemp("", "planton-e2e-prereq-doc-*.yaml")
		if err != nil {
			return nil, errors.Wrap(err, "failed to create temp file for install profile document")
		}
		if _, err := tmpFile.WriteString(doc + "\n"); err != nil {
			tmpFile.Close()
			return nil, errors.Wrap(err, "failed to write install profile document")
		}
		if err := tmpFile.Close(); err != nil {
			return nil, errors.Wrap(err, "failed to close install profile document")
		}
		paths = append(paths, tmpFile.Name())
	}
	return paths, nil
}

// scenarioDeclaredPrerequisites reads the scenario manifest's
// `planton.dev/e2e-prerequisites` annotation and returns the declared kind
// entries and manifest-path entries (recognized by containing a "/") in
// their listed order. An empty path or an absent annotation returns nil
// (the registry graph alone drives resolution); an unknown kind name errors
// loudly rather than silently skipping a dependency the scenario relies on.
func scenarioDeclaredPrerequisites(manifestPath string) ([]catalogkind.CatalogKind, []string, error) {
	if manifestPath == "" {
		return nil, nil, nil
	}
	raw, err := manifestAnnotation(manifestPath, scenarioPrerequisitesAnnotation)
	if err != nil {
		return nil, nil, errors.Wrapf(err, "reading scenario manifest %s", manifestPath)
	}
	if raw == "" {
		return nil, nil, nil
	}

	var kinds []catalogkind.CatalogKind
	var paths []string
	for _, token := range strings.Split(raw, ",") {
		token = strings.TrimSpace(token)
		if token == "" {
			continue
		}
		if strings.Contains(token, "/") {
			paths = append(paths, token)
			continue
		}
		kind := catalogkindreflect.KindFromString(token)
		if kind == catalogkind.CatalogKind_unspecified {
			return nil, nil, errors.Errorf("scenario %s declares unknown kind %q in the %s annotation", manifestPath, token, scenarioPrerequisitesAnnotation)
		}
		kinds = append(kinds, kind)
	}
	return kinds, paths, nil
}

// scenarioInstallManifestSubstitutes reads the scenario's
// e2e-prerequisite-install-manifest annotation into a kind -> absolute
// manifest path map. Every entry is `<Kind>=<repo-relative path>`; the kind
// must be registered, the path must exist, and the manifest at the path must
// declare that same kind — a substitute that installs a different kind than
// the slot it takes would silently leave the real prerequisite missing.
func scenarioInstallManifestSubstitutes(repoRoot, manifestPath string) (map[catalogkind.CatalogKind]string, error) {
	if manifestPath == "" {
		return nil, nil
	}
	raw, err := manifestAnnotation(manifestPath, ScenarioPrerequisiteInstallManifestAnnotation)
	if err != nil {
		return nil, errors.Wrapf(err, "reading scenario manifest %s", manifestPath)
	}
	if raw == "" {
		return nil, nil
	}

	substitutes := make(map[catalogkind.CatalogKind]string)
	for _, token := range strings.Split(raw, ",") {
		token = strings.TrimSpace(token)
		if token == "" {
			continue
		}
		kindName, rel, ok := strings.Cut(token, "=")
		kindName, rel = strings.TrimSpace(kindName), strings.TrimSpace(rel)
		if !ok || kindName == "" || rel == "" {
			return nil, errors.Errorf("scenario %s: %s entry %q must be <Kind>=<repo-relative manifest path>", manifestPath, ScenarioPrerequisiteInstallManifestAnnotation, token)
		}
		kind := catalogkindreflect.KindFromString(kindName)
		if kind == catalogkind.CatalogKind_unspecified {
			return nil, errors.Errorf("scenario %s: %s names unknown kind %q", manifestPath, ScenarioPrerequisiteInstallManifestAnnotation, kindName)
		}
		full := filepath.Join(repoRoot, rel)
		if !pathExists(full) {
			return nil, errors.Errorf("scenario %s: %s substitute for %s not found at %s", manifestPath, ScenarioPrerequisiteInstallManifestAnnotation, kind.String(), full)
		}
		declaredSlug, err := manifestKindSlug(full)
		if err != nil {
			return nil, errors.Wrapf(err, "scenario %s: %s substitute for %s", manifestPath, ScenarioPrerequisiteInstallManifestAnnotation, kind.String())
		}
		if declaredSlug != strings.ToLower(kind.String()) {
			return nil, errors.Errorf("scenario %s: %s substitute for %s declares kind %s — a substitute must install the kind whose slot it takes", manifestPath, ScenarioPrerequisiteInstallManifestAnnotation, kind.String(), declaredSlug)
		}
		if _, dup := substitutes[kind]; dup {
			return nil, errors.Errorf("scenario %s: %s names %s twice", manifestPath, ScenarioPrerequisiteInstallManifestAnnotation, kind.String())
		}
		substitutes[kind] = full
	}
	return substitutes, nil
}

// scenarioResidentPrerequisites reads the scenario's
// e2e-resident-prerequisites annotation: the kinds already present on the
// lane cluster, to be pruned from the chain. Unknown kind names error loudly.
func scenarioResidentPrerequisites(manifestPath string) ([]catalogkind.CatalogKind, error) {
	if manifestPath == "" {
		return nil, nil
	}
	raw, err := manifestAnnotation(manifestPath, ScenarioResidentPrerequisitesAnnotation)
	if err != nil {
		return nil, errors.Wrapf(err, "reading scenario manifest %s", manifestPath)
	}
	if raw == "" {
		return nil, nil
	}

	var kinds []catalogkind.CatalogKind
	for _, token := range strings.Split(raw, ",") {
		token = strings.TrimSpace(token)
		if token == "" {
			continue
		}
		kind := catalogkindreflect.KindFromString(token)
		if kind == catalogkind.CatalogKind_unspecified {
			return nil, errors.Errorf("scenario %s declares unknown kind %q in the %s annotation", manifestPath, token, ScenarioResidentPrerequisitesAnnotation)
		}
		kinds = append(kinds, kind)
	}
	return kinds, nil
}

// ScenarioDeclaresResidents reports whether a scenario manifest declares any
// resident prerequisites — the provider entrypoints use it to refuse the
// declaration on harness-owned clusters, where nothing is resident.
func ScenarioDeclaresResidents(manifestPath string) (bool, error) {
	residents, err := scenarioResidentPrerequisites(manifestPath)
	if err != nil {
		return false, err
	}
	return len(residents) > 0, nil
}

// manifestKindSlug reads the kind a manifest file declares and returns its
// lowercase kind directory slug, erroring on unregistered kinds so a
// mistyped manifest-path fixture fails at resolution time rather than
// mid-deploy. A path fixture may deliberately hold SEVERAL documents (e.g. a
// pair of watched namespaces) — the loader accepts exactly one document per
// call, so the file splits first, and every document must agree on the kind:
// one path entry declares one kind in the chain model.
func manifestKindSlug(manifestPath string) (string, error) {
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return "", errors.Wrapf(err, "failed to read manifest %s", manifestPath)
	}
	docs, err := manifest.SplitDocuments(raw)
	if err != nil {
		return "", errors.Wrapf(err, "failed to split manifest %s into documents", manifestPath)
	}
	if len(docs) == 0 {
		return "", errors.Errorf("manifest %s holds no documents", manifestPath)
	}

	slug := ""
	for i, doc := range docs {
		obj, err := manifest.LoadManifestBytes(doc, fmt.Sprintf("%s[doc%d]", manifestPath, i+1))
		if err != nil {
			return "", err
		}
		name := string(obj.ProtoReflect().Descriptor().Name())
		kind := catalogkindreflect.KindFromString(name)
		if kind == catalogkind.CatalogKind_unspecified {
			return "", errors.Errorf("manifest %s declares kind %q, which is not a registered catalog kind", manifestPath, name)
		}
		docSlug := strings.ToLower(kind.String())
		if slug == "" {
			slug = docSlug
		} else if slug != docSlug {
			return "", errors.Errorf("manifest %s mixes kinds across its documents (%s vs %s) — one path entry declares one kind", manifestPath, slug, docSlug)
		}
	}
	return slug, nil
}

// ManifestAnnotation reads a single metadata annotation from a KRM manifest,
// returning "" when the annotation (or the annotations map) is absent. The
// exported form serves the test entrypoints' scenario-routing needs (e.g.
// per-scenario cluster-profile selection) without duplicating manifest
// parsing outside the framework.
func ManifestAnnotation(manifestPath, key string) (string, error) {
	return manifestAnnotation(manifestPath, key)
}

// ScenarioEnginesAnnotation restricts a scenario to a subset of IaC engines
// (comma-separated: "pulumi", "terraform"). Absent = both engines, which is
// the norm and the parity bar. Use it ONLY when a scenario exercises a
// surface one engine rejects BY DOCUMENTED DESIGN — e.g. a spec arm the
// Terraform provider cannot express, guarded by a PARITY-EXCEPTION
// precondition: the scenario proving that arm live is honest about which
// engine can run it, and the other engine's lane skips with the reason
// instead of failing on its own designed rejection.
const ScenarioEnginesAnnotation = "planton.dev/e2e-engines"

// ScenarioSupportsEngine reports whether a scenario runs on the given engine
// per its ScenarioEnginesAnnotation (absent = every engine).
func ScenarioSupportsEngine(manifestPath, engine string) (bool, error) {
	value, err := manifestAnnotation(manifestPath, ScenarioEnginesAnnotation)
	if err != nil {
		return false, err
	}
	if value == "" {
		return true, nil
	}
	for _, e := range strings.Split(value, ",") {
		if strings.TrimSpace(e) == engine {
			return true, nil
		}
	}
	return false, nil
}

// SkipUnrunnableScenario skips a scenario's lane, with the reason, when the
// scenario does not run on the lane's engine (ScenarioEnginesAnnotation) or
// the owner-arranged environment it needs is unset
// (ScenarioRequiredEnvAnnotation). Every provider's lane calls it first, so
// the two declarations mean the same thing everywhere, and the prover's
// record (which reads them to know what a kind owes) agrees with what ran.
func SkipUnrunnableScenario(t testing.TB, kindDir, scenarioName, manifestPath, engine string) {
	t.Helper()
	if ok, err := ScenarioSupportsEngine(manifestPath, engine); err != nil {
		t.Fatalf("reading engine restriction for scenario %s/%s: %v", kindDir, scenarioName, err)
	} else if !ok {
		t.Skipf("scenario %s/%s does not run on engine %s (per %s)", kindDir, scenarioName, engine, ScenarioEnginesAnnotation)
	}
	if missing, err := ScenarioMissingRequiredEnv(manifestPath); err != nil {
		t.Fatalf("reading required-env declaration for scenario %s/%s: %v", kindDir, scenarioName, err)
	} else if len(missing) > 0 {
		t.Skipf("scenario %s/%s needs owner-arranged environment variables that are unset: %s (per %s)",
			kindDir, scenarioName, strings.Join(missing, ", "), ScenarioRequiredEnvAnnotation)
	}
}

// ScenarioRequiredEnvAnnotation names the PLANTON_E2E_* environment
// variables (comma-separated) a scenario cannot run without — external
// credentials a committed manifest carries only as ${E2E_ENV:...} tokens
// (a sandbox account PAT, an owner-arranged tenant). Unset token
// variables FAIL expansion loudly by design (the right behavior when a
// batch bootstrap was SUPPOSED to export them), so a scenario whose
// tokens are owner-arranged must declare them here: lanes then SKIP it
// with the reason when the environment does not carry the arrangement —
// an honest deferral instead of a false failure — and run it live
// wherever the variables are exported.
const ScenarioRequiredEnvAnnotation = "planton.dev/e2e-required-env"

// ScenarioMissingRequiredEnv returns the declared-but-unset environment
// variable names per ScenarioRequiredEnvAnnotation (absent = none).
func ScenarioMissingRequiredEnv(manifestPath string) ([]string, error) {
	value, err := manifestAnnotation(manifestPath, ScenarioRequiredEnvAnnotation)
	if err != nil {
		return nil, err
	}
	if value == "" {
		return nil, nil
	}
	var missing []string
	for _, name := range strings.Split(value, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if os.Getenv(name) == "" {
			missing = append(missing, name)
		}
	}
	return missing, nil
}

// manifestAnnotation reads a single metadata annotation from a KRM manifest,
// returning "" when the annotation (or the annotations map) is absent.
// manifestAnnotation reads one metadata annotation straight from the YAML document, never through
// the kind's typed message. Annotations are read from the scenario file as authored, before its
// tokens expand, and a run token standing in a typed field (a number like
// ${E2E_UNIX_TIME_PLUS:30d}) cannot parse into the kind's message until then -- annotations are
// metadata, so reading them must not depend on the spec parsing.
func manifestAnnotation(manifestPath, key string) (string, error) {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return "", errors.Wrapf(err, "reading %s", manifestPath)
	}
	var document struct {
		Metadata struct {
			Annotations map[string]string `json:"annotations"`
		} `json:"metadata"`
	}
	if err := yaml.Unmarshal(data, &document); err != nil {
		return "", errors.Wrapf(err, "reading metadata.annotations of %s", manifestPath)
	}
	return document.Metadata.Annotations[key], nil
}

// manifestMetadataName reads metadata.name from a KRM manifest. The name keys
// the deployed instance's outputs in DependencyOutputs, which is what lets a
// reference address one specific instance of a multi-instance prerequisite.
func manifestMetadataName(manifestPath string) (string, error) {
	obj, err := manifest.LoadManifest(manifestPath)
	if err != nil {
		return "", err
	}
	top := obj.ProtoReflect()
	metaFd := top.Descriptor().Fields().ByName("metadata")
	if metaFd == nil || metaFd.Kind() != protoreflect.MessageKind {
		return "", errors.Errorf("manifest %s has no metadata message", manifestPath)
	}
	nameFd := metaFd.Message().Fields().ByName("name")
	if nameFd == nil {
		return "", errors.Errorf("manifest %s metadata has no name field", manifestPath)
	}
	name := top.Get(metaFd).Message().Get(nameFd).String()
	if name == "" {
		return "", errors.Errorf("manifest %s has an empty metadata.name", manifestPath)
	}
	return name, nil
}

// kindProviderDir is the catalog directory of the provider a kind belongs to
// (catalog/<provider>/<kind>), read from the kind's registry metadata rather
// than assumed from the kind under test.
func kindProviderDir(slug string) (string, error) {
	kind := catalogkindreflect.KindFromString(slug)
	if kind == catalogkind.CatalogKind_unspecified {
		return "", errors.Errorf("cannot resolve %q to a catalog kind, so its provider's catalog directory cannot be located", slug)
	}
	meta, err := catalogkindreflect.KindMeta(kind)
	if err != nil {
		return "", errors.Wrapf(err, "no kind metadata for %s", kind)
	}
	return catalogkindreflect.ProviderDirName(meta.Provider), nil
}

// registeredHarness is another provider's harness a suite lends the runner for
// its prerequisites, set up on first use.
type registeredHarness struct {
	harness  provider.Harness
	once     sync.Once
	setupErr error
	// setUp records a successful Setup, so teardown touches only harnesses a
	// scenario actually used.
	setUp bool
}

var (
	dependencyHarnessesMu sync.Mutex
	// dependencyHarnesses holds, by provider directory name, the harnesses of
	// providers OTHER than a suite's own that its scenarios deploy prerequisites
	// from.
	dependencyHarnesses = map[string]*registeredHarness{}
)

// RegisterDependencyHarness lends the runner another provider's harness, for
// scenarios whose prerequisites include that provider's kinds -- an Auth0
// custom domain's verification waits for a Cloudflare DNS record, so the Auth0
// suite registers the Cloudflare harness. Such a prerequisite deploys from its
// own provider's module with that provider's ambient credentials, and the
// registered harness verifies it. The harness is set up on first use, so a
// suite whose cross-provider scenarios are skipped (their required environment
// unset) never needs that provider's credentials. Call it from the suite's
// TestMain, and TeardownDependencyHarnesses after the tests.
func RegisterDependencyHarness(providerDir string, harness provider.Harness) {
	dependencyHarnessesMu.Lock()
	defer dependencyHarnessesMu.Unlock()
	dependencyHarnesses[providerDir] = &registeredHarness{harness: harness}
}

// TeardownDependencyHarnesses tears down every registered harness that was set
// up, returning the aggregated failures.
func TeardownDependencyHarnesses(ctx context.Context) error {
	dependencyHarnessesMu.Lock()
	defer dependencyHarnessesMu.Unlock()
	var failures []error
	for providerDir, registered := range dependencyHarnesses {
		if !registered.setUp {
			continue
		}
		if err := registered.harness.Teardown(ctx); err != nil {
			failures = append(failures, errors.Wrapf(err, "tearing down the %s dependency harness", providerDir))
		}
	}
	return stderrors.Join(failures...)
}

// dependencyHarness returns the harness that verifies a prerequisite and the
// provider directory its module lives under: the kind's own harness for a
// kind of the kind's provider, the registered harness (set up once, on
// first use) for another provider's kind.
func dependencyHarness(kindProvider, slug string, kindHarness provider.Harness) (provider.Harness, string, error) {
	depProvider, err := kindProviderDir(slug)
	if err != nil {
		return nil, "", err
	}
	if depProvider == kindProvider {
		return kindHarness, depProvider, nil
	}

	dependencyHarnessesMu.Lock()
	registered, ok := dependencyHarnesses[depProvider]
	dependencyHarnessesMu.Unlock()
	if !ok {
		return nil, "", errors.Errorf(
			"prerequisite %q is a %s kind, and the %s suite registered no %s harness to deploy and verify it with -- "+
				"call runner.RegisterDependencyHarness(%q, <the %s harness>) in the suite's TestMain",
			slug, depProvider, kindProvider, depProvider, depProvider, depProvider)
	}
	registered.once.Do(func() {
		registered.setupErr = registered.harness.Setup(context.Background())
		registered.setUp = registered.setupErr == nil
	})
	if registered.setupErr != nil {
		return nil, "", errors.Wrapf(registered.setupErr,
			"the %s harness could not be set up to deploy prerequisite %q (its credentials are read from the environment, as the %s suite reads them)",
			depProvider, slug, depProvider)
	}
	return registered.harness, depProvider, nil
}

// leftoverFixtureHint names the likely cause when a dependency's create is
// refused because its object already exists: an earlier lane's create was cut
// off midway, so the object is in the cloud but in no state, and every later
// lane that needs it fails the same way until it is removed.
func leftoverFixtureHint(err error) string {
	text := err.Error()
	for _, p := range []string{"already exists", "AlreadyExists", "EntityAlreadyExists", "ResourceExistsException", "409"} {
		if strings.Contains(text, p) {
			return " (it already exists in the cloud but in no state: most likely an earlier lane's create was cut off midway; remove that object and run again)"
		}
	}
	return ""
}
