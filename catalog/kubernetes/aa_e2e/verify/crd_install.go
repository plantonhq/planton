package verify

import (
	"context"
	"fmt"
	"os/exec"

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
