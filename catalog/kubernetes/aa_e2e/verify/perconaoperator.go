package verify

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
	"github.com/pkg/errors"
)

// helmFullname reproduces Helm's standard fullname template: when the
// release name already contains the chart name the fullname collapses to
// the release name; otherwise it is "<release>-<chart>". Both Percona
// operator charts use the standard helper, so the operator Deployment's
// name is computable from the release name the modules pin to
// metadata.name. (The 63-character cut only bites names longer than any
// lane uses.)
func helmFullname(release, chart string) string {
	if strings.Contains(release, chart) {
		return release
	}
	return release + "-" + chart
}

// psmdbOperatorCrds are the CRDs the psmdb-operator chart carries in its
// crds/ directory; the modules derive them from the pinned chart and own
// their lifecycle.
var psmdbOperatorCrds = []string{
	"perconaservermongodbs.psmdb.percona.com",
	"perconaservermongodbbackups.psmdb.percona.com",
	"perconaservermongodbrestores.psmdb.percona.com",
}

// psmdbClusterSyncCrd joined the chart at 1.23.0 (live migration between
// clusters).
const psmdbClusterSyncCrd = "perconaservermongodbclustersyncs.psmdb.percona.com"

var psmdbClusterSyncSince = semver.MustParse("1.23.0")

// psmdbVpaSince is the first chart whose PerconaServerMongoDB schema carries
// spec.vpa; the upgrade lane reads it to prove the served schema moved with
// the chart, not only the stamp.
var psmdbVpaSince = semver.MustParse("1.24.0")

// psmdbDefaultChartVersion mirrors the spec's default pin.
const psmdbDefaultChartVersion = "1.24.0"

// psmdbOperatorCrdsAt is the CRD set the chart carries at a version.
func psmdbOperatorCrdsAt(version string) []string {
	crds := append([]string{}, psmdbOperatorCrds...)
	if v, err := semver.NewVersion(version); err == nil && !v.LessThan(psmdbClusterSyncSince) {
		crds = append(crds, psmdbClusterSyncCrd)
	}
	return crds
}

// PsmdbOperatorInstallVerifier checks a Percona Operator for MongoDB
// install: the operator Deployment Available and the module-owned CRDs
// Established and stamped with the manifest's chart version — the
// preconditions every KubernetesMongodb apply depends on. Destroy asserts
// the CRD posture the manifest declares: kept (the default) or deleted
// (crds.keepOnUninstall: false). The upgrade lane re-runs VerifyExists
// against the upgraded manifest, so the stamp check, and at 1.24.0 or later
// the served spec.vpa field, are what prove "a chart bump carried its
// definitions" — which Helm's own crds/ install never does.
type PsmdbOperatorInstallVerifier struct {
	Namespace string
	// ReleaseName is the Helm release (the module pins it to
	// metadata.name); the Deployment name derives from it via the chart's
	// standard fullname helper.
	ReleaseName string
	// The CRD-lifecycle assertions every kind on the primitive shares.
	helmCRDLifecycle
}

// newPsmdbOperatorInstallVerifier reads the lifecycle-relevant spec fields
// so the same verifier serves the plain, upgrade, cleanup, reinstall and
// refusal lanes.
func newPsmdbOperatorInstallVerifier(manifestPath, releaseName, namespace string) *PsmdbOperatorInstallVerifier {
	lifecycle := readHelmCRDLifecycle(manifestPath, psmdbDefaultChartVersion, "psmdb-operator", nil)
	lifecycle.CRDs = psmdbOperatorCrdsAt(lifecycle.ChartVersion)
	return &PsmdbOperatorInstallVerifier{
		Namespace:        namespace,
		ReleaseName:      releaseName,
		helmCRDLifecycle: lifecycle,
	}
}

func (v *PsmdbOperatorInstallVerifier) VerifyExists(ctx context.Context, kubeconfig string) error {
	deployment := helmFullname(v.ReleaseName, "psmdb-operator")
	fmt.Printf("  [verify] percona mongodb operator %q in namespace %q\n", deployment, v.Namespace)

	if err := KubectlResourceExists(ctx, kubeconfig, "namespace", v.Namespace, ""); err != nil {
		return errors.Wrapf(err, "namespace %q not found for the psmdb operator", v.Namespace)
	}
	if err := kubectlWait(ctx, kubeconfig, "deployment", deployment, v.Namespace,
		"condition=Available", 3*time.Minute); err != nil {
		return errors.Wrap(err, "psmdb operator deployment not available")
	}
	if err := v.verifyEstablishedAndStamped(ctx, kubeconfig); err != nil {
		return err
	}
	if version, err := semver.NewVersion(v.ChartVersion); err == nil && !version.LessThan(psmdbVpaSince) && v.InstallCrds {
		out, err := kubectlGetJSONPath(ctx, kubeconfig, "crd", "perconaservermongodbs.psmdb.percona.com", "",
			"{.spec.versions[?(@.storage==true)].schema.openAPIV3Schema.properties.spec.properties.vpa.type}")
		if err != nil {
			return errors.Wrap(err, "reading the served PerconaServerMongoDB schema")
		}
		if strings.TrimSpace(out) == "" {
			return errors.Errorf("the PerconaServerMongoDB definition on the cluster has no spec.vpa, which chart %s carries: the definitions did not move with the chart", v.ChartVersion)
		}
	}
	return nil
}

func (v *PsmdbOperatorInstallVerifier) VerifyAbsent(ctx context.Context, kubeconfig string) error {
	deployment := helmFullname(v.ReleaseName, "psmdb-operator")
	if err := KubectlResourceAbsent(ctx, kubeconfig, "deployment", deployment, v.Namespace); err != nil {
		return err
	}
	return v.verifyDestroyPosture(ctx, kubeconfig)
}

// VerifyExpectedDeployFailure pins a refused deploy or upgrade to the
// primitive's three-part refusal (see helmCRDLifecycle).
func (v *PsmdbOperatorInstallVerifier) VerifyExpectedDeployFailure(ctx context.Context, kubeconfig, expectation string, deployErr error) error {
	return v.verifyRefusal(ctx, kubeconfig, expectation, deployErr)
}

// PxcOperatorInstallVerifier checks a Percona Operator for MySQL (PXC)
// installation: the operator Deployment Available and the
// PerconaXtraDBCluster CRDs Established — the preconditions every
// KubernetesMysql apply depends on. Widened-watch installs additionally
// assert the module-owned validation webhook: present (and pointing at
// THIS install's namespace) while deployed, and GONE after destroy — a
// stranded Fail-closed webhook would brick every future
// PerconaXtraDBCluster admission in the cluster, which is exactly the
// failure the module's ownership of the object exists to prevent.
type PxcOperatorInstallVerifier struct {
	Namespace   string
	ReleaseName string
	// WatchWidened mirrors the manifest's watch block: cluster-wide or a
	// namespace fence — the arms in which the webhook is module-owned.
	WatchWidened bool
}

// pxcWebhookName is the operator's fixed cluster-scoped webhook object
// name (upstream registers exactly one per cluster).
const pxcWebhookName = "percona-xtradbcluster-webhook"

// pxcWatchWidened reads the manifest's watch block: cluster-wide or a
// non-empty namespace fence both widen the operator's scope (the arms in
// which the modules own the validation webhook).
func pxcWatchWidened(spec map[string]interface{}) bool {
	watch, ok := spec["watch"].(map[string]interface{})
	if !ok {
		return false
	}
	if clusterWide, ok := watch["cluster_wide"].(bool); ok && clusterWide {
		return true
	}
	if namespaces, ok := watch["namespaces"].([]interface{}); ok && len(namespaces) > 0 {
		return true
	}
	return false
}

func (v *PxcOperatorInstallVerifier) VerifyExists(ctx context.Context, kubeconfig string) error {
	deployment := helmFullname(v.ReleaseName, "pxc-operator")
	fmt.Printf("  [verify] percona mysql (pxc) operator %q in namespace %q\n", deployment, v.Namespace)

	if err := KubectlResourceExists(ctx, kubeconfig, "namespace", v.Namespace, ""); err != nil {
		return errors.Wrapf(err, "namespace %q not found for the pxc operator", v.Namespace)
	}
	if err := kubectlWait(ctx, kubeconfig, "deployment", deployment, v.Namespace,
		"condition=Available", 3*time.Minute); err != nil {
		return errors.Wrap(err, "pxc operator deployment not available")
	}

	for _, crd := range []string{
		"perconaxtradbclusters.pxc.percona.com",
		"perconaxtradbclusterbackups.pxc.percona.com",
		"perconaxtradbclusterrestores.pxc.percona.com",
	} {
		if err := kubectlWait(ctx, kubeconfig, "crd", crd, "",
			"condition=Established", 2*time.Minute); err != nil {
			return errors.Wrapf(err, "CRD %s not established", crd)
		}
	}

	if v.WatchWidened {
		// The module-owned webhook must exist and route to THIS install's
		// namespace (the upstream update path never corrects a stale
		// service pointer, so the pointer is the assertion that matters).
		out, err := kubectlGetJSONPath(ctx, kubeconfig,
			"validatingwebhookconfiguration", pxcWebhookName, "",
			"{.webhooks[0].clientConfig.service.namespace}")
		if err != nil {
			return errors.Wrapf(err, "module-owned webhook %s not found", pxcWebhookName)
		}
		if strings.TrimSpace(out) != v.Namespace {
			return errors.Errorf("webhook %s routes to namespace %q, want %q",
				pxcWebhookName, strings.TrimSpace(out), v.Namespace)
		}
	}
	return nil
}

func (v *PxcOperatorInstallVerifier) VerifyAbsent(ctx context.Context, kubeconfig string) error {
	// The pxc-operator chart's CRDs survive by the Helm-native crds/
	// posture — Deployment only.
	deployment := helmFullname(v.ReleaseName, "pxc-operator")
	if err := KubectlResourceAbsent(ctx, kubeconfig, "deployment", deployment, v.Namespace); err != nil {
		return err
	}

	if v.WatchWidened {
		// The webhook must be GONE with the resource — a survivor is the
		// cluster-bricking orphan the module's ownership prevents.
		if err := KubectlResourceAbsent(ctx, kubeconfig,
			"validatingwebhookconfiguration", pxcWebhookName, ""); err != nil {
			return errors.Wrap(err, "module-owned validation webhook survived destroy")
		}
	}
	return nil
}
