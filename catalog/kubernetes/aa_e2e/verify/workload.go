package verify

import (
	"context"
	"strings"

	"github.com/pkg/errors"
)

// WorkloadVerifier checks that a workload (deployment, statefulset, etc.) exists or is absent.
type WorkloadVerifier struct {
	Namespace string
	Kind      string
	Name      string
	// SizeLane is the replica-ownership lane the scenario runs, if any
	// (workloadsize.go).
	SizeLane workloadSizeLane
}

// newWorkloadVerifier builds the verifier for a workload scenario.
func newWorkloadVerifier(manifestPath string, info *ManifestInfo, kind string) *WorkloadVerifier {
	return &WorkloadVerifier{
		Namespace: info.Namespace,
		Kind:      kind,
		Name:      info.Name,
		SizeLane:  workloadSizeLaneFor(manifestPath),
	}
}

func (v *WorkloadVerifier) VerifyExists(ctx context.Context, kubeconfig string) error {
	if err := KubectlResourceExists(ctx, kubeconfig, v.Kind, v.Name, v.Namespace); err != nil {
		return err
	}
	if v.SizeLane != "" {
		return v.proveSize(ctx, kubeconfig)
	}
	return nil
}

func (v *WorkloadVerifier) VerifyAbsent(ctx context.Context, kubeconfig string) error {
	return KubectlResourceAbsent(ctx, kubeconfig, v.Kind, v.Name, v.Namespace)
}

// failureEngineUnsupportedVolumeSource is a workload refused at plan because
// its volume mounts carry a source the OpenTofu engine cannot write (the
// clusterTrustBundle and podCertificate projections): the refusal names the
// engine to use, and nothing reaches the cluster.
const failureEngineUnsupportedVolumeSource = "engine-unsupported-volume-source"

// failureRolloutNeverReady is a first deploy whose pods never become ready
// (the app reads a key of a Secret that does not exist): the create fails on
// the rollout and leaves the Deployment behind, so the lane's destroy that
// follows proves a workload whose first rollout failed can still be removed.
const failureRolloutNeverReady = "rollout-never-ready"

// VerifyExpectedDeployFailure pins the one designed workload refusal: the
// plan explains itself (the unsupported sources and the engine that writes
// them) and the workload was never created.
func (v *WorkloadVerifier) VerifyExpectedDeployFailure(ctx context.Context, kubeconfig, expectation string, deployErr error) error {
	if expectation == failureRolloutNeverReady {
		return v.verifyRolloutNeverReady(ctx, kubeconfig, deployErr)
	}
	if expectation != failureEngineUnsupportedVolumeSource {
		return errors.Errorf("workload verifier pins no deploy failure %q", expectation)
	}
	if deployErr == nil {
		return errors.New("expected the plan to refuse the workload's volume sources, but the deploy succeeded")
	}
	// OpenTofu wraps its error text across lines; compare it as one line.
	text := strings.Join(strings.Fields(deployErr.Error()), " ")
	for _, want := range []string{"not supported on the OpenTofu engine", "planton.dev/provisioner to pulumi"} {
		if !strings.Contains(text, want) {
			return errors.Errorf("the refusal does not say %q -- got: %s", want, text)
		}
	}
	return v.VerifyAbsent(ctx, kubeconfig)
}

// verifyRolloutNeverReady pins the failed first rollout: the deploy failed on
// the workload never becoming ready, and the workload was created (it is the
// destroy after this that the scenario proves).
func (v *WorkloadVerifier) verifyRolloutNeverReady(ctx context.Context, kubeconfig string, deployErr error) error {
	if deployErr == nil {
		return errors.New("expected the first rollout to fail, but the deploy succeeded")
	}
	text := strings.ToLower(strings.Join(strings.Fields(deployErr.Error()), " "))
	if !strings.Contains(text, "progress deadline") && !strings.Contains(text, "rollout") && !strings.Contains(text, "timeout") {
		return errors.Errorf("the deploy failed, but not on the rollout -- got: %s", deployErr.Error())
	}
	return KubectlResourceExists(ctx, kubeconfig, v.Kind, v.Name, v.Namespace)
}
