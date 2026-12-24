package verify

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
)

// CertManagerInstallVerifier checks a cert-manager installation: the three
// component Deployments are Available and the core CRDs are Established —
// the exact preconditions every Issuer/Certificate apply depends on.
type CertManagerInstallVerifier struct {
	Namespace     string
	ComponentName string
	// ManifestPath is read on destroy for spec.crds.keepOnUninstall, which
	// decides whether the CRDs must be gone or must have survived.
	ManifestPath string
}

// certManagerCRDs are the CRDs the cert-manager chart installs.
var certManagerCRDs = []string{
	"certificaterequests.cert-manager.io",
	"certificates.cert-manager.io",
	"challenges.acme.cert-manager.io",
	"clusterissuers.cert-manager.io",
	"issuers.cert-manager.io",
	"orders.acme.cert-manager.io",
}

func (v *CertManagerInstallVerifier) VerifyExists(ctx context.Context, kubeconfig string) error {
	fmt.Printf("  [verify] cert-manager installation %q in namespace %q\n", v.ComponentName, v.Namespace)

	if err := KubectlResourceExists(ctx, kubeconfig, "namespace", v.Namespace, ""); err != nil {
		return errors.Wrapf(err, "namespace %q not found for cert-manager %q", v.Namespace, v.ComponentName)
	}

	for _, deployment := range []string{"cert-manager", "cert-manager-webhook", "cert-manager-cainjector"} {
		if err := kubectlWait(ctx, kubeconfig, "deployment", deployment, v.Namespace,
			"condition=Available", 2*time.Minute); err != nil {
			return errors.Wrapf(err, "deployment %q not available in namespace %q", deployment, v.Namespace)
		}
	}

	for _, crd := range []string{"certificates.cert-manager.io", "issuers.cert-manager.io", "clusterissuers.cert-manager.io"} {
		if err := kubectlWait(ctx, kubeconfig, "crd", crd, "",
			"condition=Established", time.Minute); err != nil {
			return errors.Wrapf(err, "CRD %q not established", crd)
		}
	}

	return nil
}

// VerifyAbsent checks the destroy: the namespace (created by the module when
// create_namespace is set) is gone, and the CRDs did what the manifest's
// crds.keepOnUninstall asked. A kept CRD set is proven to survive and is then
// removed, so the shared cluster returns to zero: CRDs left behind with no
// cert-manager running make other operators' cert-manager checks fail (the
// Percona MongoDB operator parks every new cluster in error; see
// kubernetesmongodb's GUIDE.md). Every other lane turns the keep off
// (e2e/README.md, "kept CRDs outlive their lane").
func (v *CertManagerInstallVerifier) VerifyAbsent(ctx context.Context, kubeconfig string) error {
	if err := KubectlResourceAbsent(ctx, kubeconfig, "namespace", v.Namespace, ""); err != nil {
		return err
	}
	keep, err := v.keepsCRDsOnUninstall()
	if err != nil {
		return err
	}
	if !keep {
		for _, crd := range certManagerCRDs {
			if err := KubectlResourceAbsent(ctx, kubeconfig, "crd", crd, ""); err != nil {
				return errors.Wrapf(err, "CRD %q still present after destroy although crds.keepOnUninstall is false", crd)
			}
		}
		return nil
	}
	for _, crd := range certManagerCRDs {
		if err := KubectlResourceExists(ctx, kubeconfig, "crd", crd, ""); err != nil {
			return errors.Wrapf(err, "CRD %q must survive the destroy of %q (crds.keepOnUninstall) but is gone", crd, v.ComponentName)
		}
	}
	fmt.Printf("  [verify] DESTROY: the cert-manager CRDs of %q are kept, as asked; removing them\n", v.ComponentName)
	args := append([]string{"--kubeconfig", kubeconfig, "delete", "crd", "--ignore-not-found"}, certManagerCRDs...)
	if out, err := exec.CommandContext(ctx, "kubectl", args...).CombinedOutput(); err != nil {
		return errors.Errorf("cleaning up the kept cert-manager CRDs of %q: %v: %s", v.ComponentName, err, string(out))
	}
	return nil
}

// keepsCRDsOnUninstall reads spec.crds.keepOnUninstall from the scenario's
// manifest; unset means the kind's default, true.
func (v *CertManagerInstallVerifier) keepsCRDsOnUninstall() (bool, error) {
	data, err := os.ReadFile(v.ManifestPath)
	if err != nil {
		return false, errors.Wrapf(err, "reading the cert-manager manifest %s", v.ManifestPath)
	}
	var manifest struct {
		Spec struct {
			Crds struct {
				KeepOnUninstall *bool `yaml:"keepOnUninstall"`
			} `yaml:"crds"`
		} `yaml:"spec"`
	}
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return false, errors.Wrapf(err, "parsing the cert-manager manifest %s", v.ManifestPath)
	}
	if manifest.Spec.Crds.KeepOnUninstall == nil {
		return true, nil
	}
	return *manifest.Spec.Crds.KeepOnUninstall, nil
}

// IssuerVerifier checks a cert-manager Issuer or ClusterIssuer reaches the
// Ready condition. In-cluster backends (self-signed, CA) become Ready
// without any external dependency, so Ready is a fair kind-cluster
// assertion for them.
type IssuerVerifier struct {
	// "issuer" or "clusterissuer".
	Kind      string
	Name      string
	Namespace string // empty for ClusterIssuer
}

func (v *IssuerVerifier) VerifyExists(ctx context.Context, kubeconfig string) error {
	fmt.Printf("  [verify] %s %q ready\n", v.Kind, v.Name)

	if err := KubectlResourceExists(ctx, kubeconfig, v.Kind, v.Name, v.Namespace); err != nil {
		return err
	}
	return kubectlWait(ctx, kubeconfig, v.Kind, v.Name, v.Namespace, "condition=Ready", 2*time.Minute)
}

func (v *IssuerVerifier) VerifyAbsent(ctx context.Context, kubeconfig string) error {
	return KubectlResourceAbsent(ctx, kubeconfig, v.Kind, v.Name, v.Namespace)
}

// CertificateVerifier checks REAL issuance: the Certificate reaches Ready
// and the target TLS Secret materializes with certificate and key data —
// the customer-grade proof that the whole chain (issuer, order, signing,
// secret write-back) actually worked.
type CertificateVerifier struct {
	Name       string
	Namespace  string
	SecretName string
}

func (v *CertificateVerifier) VerifyExists(ctx context.Context, kubeconfig string) error {
	fmt.Printf("  [verify] certificate %q issuance into secret %q\n", v.Name, v.SecretName)

	if err := KubectlResourceExists(ctx, kubeconfig, "certificate", v.Name, v.Namespace); err != nil {
		return err
	}
	if err := kubectlWait(ctx, kubeconfig, "certificate", v.Name, v.Namespace,
		"condition=Ready", 3*time.Minute); err != nil {
		return errors.Wrapf(err, "certificate %q never became Ready", v.Name)
	}

	// The signed material must actually be in the Secret.
	out, err := exec.CommandContext(ctx, "kubectl", "--kubeconfig", kubeconfig,
		"get", "secret", v.SecretName, "-n", v.Namespace,
		"-o", "jsonpath={.data.tls\\.crt}").Output()
	if err != nil || len(strings.TrimSpace(string(out))) == 0 {
		return errors.Errorf("secret %q has no tls.crt data (issuance did not complete)", v.SecretName)
	}
	out, err = exec.CommandContext(ctx, "kubectl", "--kubeconfig", kubeconfig,
		"get", "secret", v.SecretName, "-n", v.Namespace,
		"-o", "jsonpath={.data.tls\\.key}").Output()
	if err != nil || len(strings.TrimSpace(string(out))) == 0 {
		return errors.Errorf("secret %q has no tls.key data (issuance did not complete)", v.SecretName)
	}

	return nil
}

func (v *CertificateVerifier) VerifyAbsent(ctx context.Context, kubeconfig string) error {
	return KubectlResourceAbsent(ctx, kubeconfig, "certificate", v.Name, v.Namespace)
}

// kubectlWait shells out to `kubectl wait` — the same condition-polling the
// kubectl CLI gives users, so a verifier pass means the user's own wait
// would pass too.
func kubectlWait(ctx context.Context, kubeconfig, kind, name, namespace, condition string, timeout time.Duration) error {
	args := []string{"--kubeconfig", kubeconfig, "wait", kind + "/" + name,
		"--for", condition, "--timeout", timeout.String()}
	if namespace != "" {
		args = append(args, "-n", namespace)
	}
	out, err := exec.CommandContext(ctx, "kubectl", args...).CombinedOutput()
	if err != nil {
		return errors.Errorf("kubectl wait %s/%s --for %s failed: %s", kind, name, condition, strings.TrimSpace(string(out)))
	}
	return nil
}
