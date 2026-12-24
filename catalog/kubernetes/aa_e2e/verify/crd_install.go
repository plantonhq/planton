package verify

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/pkg/errors"
)

// CRDInstallVerifier checks components that install Custom Resource Definitions
// without deploying any pods or services. Verification confirms each expected
// CRD is registered in the API server.
//
// This is the first non-pod verifier type in the framework. It exists because
// components like GatewayAPICRDs apply upstream YAML manifests that only create
// cluster-scoped CRD objects.
type CRDInstallVerifier struct {
	ComponentName string
	CRDNames      []string
	// KeptOnDestroy is true for a kind whose destroy leaves its CRDs on the
	// cluster by design. The lane then proves they survived and removes them,
	// so the shared cluster returns to zero.
	KeptOnDestroy bool
}

func (v *CRDInstallVerifier) VerifyExists(ctx context.Context, kubeconfig string) error {
	fmt.Printf("  [verify] CRD install component %q -- checking %d CRDs\n", v.ComponentName, len(v.CRDNames))

	for _, crdName := range v.CRDNames {
		if err := KubectlResourceExists(ctx, kubeconfig, "crd", crdName, ""); err != nil {
			return errors.Wrapf(err, "CRD %q not registered for component %q", crdName, v.ComponentName)
		}
	}

	return nil
}

func (v *CRDInstallVerifier) VerifyAbsent(ctx context.Context, kubeconfig string) error {
	if v.KeptOnDestroy {
		return v.verifyKeptThenCleanUp(ctx, kubeconfig)
	}

	for _, crdName := range v.CRDNames {
		if err := KubectlResourceAbsent(ctx, kubeconfig, "crd", crdName, ""); err != nil {
			return errors.Wrapf(err, "CRD %q still present after destroy for component %q", crdName, v.ComponentName)
		}
	}

	return nil
}

func (v *CRDInstallVerifier) verifyKeptThenCleanUp(ctx context.Context, kubeconfig string) error {
	for _, crdName := range v.CRDNames {
		if err := KubectlResourceExists(ctx, kubeconfig, "crd", crdName, ""); err != nil {
			return errors.Wrapf(err, "CRD %q must survive the destroy of component %q but is gone", crdName, v.ComponentName)
		}
	}
	fmt.Printf("  [verify] DESTROY: the CRDs of %q are kept, as designed\n", v.ComponentName)

	args := append([]string{"--kubeconfig", kubeconfig, "delete", "crd", "--ignore-not-found"}, v.CRDNames...)
	if out, err := exec.CommandContext(ctx, "kubectl", args...).CombinedOutput(); err != nil {
		return errors.Errorf("cleaning up the kept CRDs of component %q: %v: %s", v.ComponentName, err, string(out))
	}
	return nil
}

// failureGatewayChannelSwitch is a switch from the standard to the
// experimental channel while upstream's safe-upgrades policy is bound:
// KubernetesGatewayApiCrds refuses it at plan time (preflight.tf,
// preflight.go), before any CRD changes.
const failureGatewayChannelSwitch = "gateway-channel-switch"

// VerifyExpectedDeployFailure pins a refused deploy: the refusal's own words,
// and the CRDs still on the standard channel, so nothing was sent.
func (v *CRDInstallVerifier) VerifyExpectedDeployFailure(ctx context.Context, kubeconfig, expectation string, deployErr error) error {
	if expectation != failureGatewayChannelSwitch {
		return errors.Errorf("CRD install component %q has no expected failure %q", v.ComponentName, expectation)
	}
	if deployErr == nil {
		return errors.Errorf("component %q: the channel switch was expected to be refused, but the deploy succeeded", v.ComponentName)
	}
	// OpenTofu wraps a precondition's message at 80 columns, so whitespace
	// is collapsed before matching.
	text := strings.Join(strings.Fields(deployErr.Error()), " ")
	for _, phrase := range []string{
		"upstream's safe-upgrades admission policy refuses experimental CRDs over standard ones",
		"kubectl delete validatingadmissionpolicybinding safe-upgrades.gateway.networking.k8s.io",
	} {
		if !strings.Contains(text, phrase) {
			return errors.Errorf("component %q: the refusal does not say %q; it said: %s", v.ComponentName, phrase, text)
		}
	}
	out, err := exec.CommandContext(ctx, "kubectl", "--kubeconfig", kubeconfig, "get", "crd",
		"gateways.gateway.networking.k8s.io", "-o", "jsonpath={.metadata.annotations.gateway\\.networking\\.k8s\\.io/channel}").CombinedOutput()
	if err != nil {
		return errors.Errorf("component %q: reading the CRDs' channel after the refusal: %v: %s", v.ComponentName, err, string(out))
	}
	if channel := strings.TrimSpace(string(out)); channel != "standard" {
		return errors.Errorf("component %q: the refused switch changed the CRDs' channel to %q", v.ComponentName, channel)
	}
	fmt.Printf("  [verify] UPGRADE-EXPECT-FAIL: the channel switch of %q was refused before any CRD changed\n", v.ComponentName)
	return nil
}
