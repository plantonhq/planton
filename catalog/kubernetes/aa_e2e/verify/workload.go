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
	if err := requireCatalogFieldManager(ctx, kubeconfig, v.Kind, v.Name, v.Namespace); err != nil {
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

// failureRolloutNeverReady is a first deploy whose pods never become ready
// (the app reads a key of a Secret that does not exist): the create fails on
// the rollout and leaves the Deployment behind, so the lane's destroy that
// follows proves a workload whose first rollout failed can still be removed.
const failureRolloutNeverReady = "rollout-never-ready"

// VerifyExpectedDeployFailure pins the one designed workload failure: a first
// rollout that never becomes ready.
func (v *WorkloadVerifier) VerifyExpectedDeployFailure(ctx context.Context, kubeconfig, expectation string, deployErr error) error {
	if expectation != failureRolloutNeverReady {
		return errors.Errorf("workload verifier pins no deploy failure %q", expectation)
	}
	return v.verifyRolloutNeverReady(ctx, kubeconfig, deployErr)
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
