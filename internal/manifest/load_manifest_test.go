package manifest

import (
	"strings"
	"testing"

	kubernetesdeploymentv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesdeployment/v1alpha1"
)

// TestLoadManifestBytesDiagnosesFailures locks the load-error contract: when
// the manifest does not fit its schema, the error itself -- not just a styled
// display path -- names the real YAML line, the field path, and the fix.
func TestLoadManifestBytesDiagnosesFailures(t *testing.T) {
	manifest := `apiVersion: aws.planton.dev/v1alpha1
kind: AwsSecurityGroup
metadata:
  name: probe
spec:
  region: us-east-1
  vpcId: [vpc-12345]
  description: probe group
`
	_, err := LoadManifestBytes([]byte(manifest), "probe.yaml")
	if err == nil {
		t.Fatal("expected load failure")
	}
	mle, ok := err.(*ManifestLoadError)
	if !ok {
		t.Fatalf("expected ManifestLoadError, got %T: %v", err, err)
	}
	if mle.Kind != "AwsSecurityGroup" || len(mle.Mismatches) == 0 {
		t.Fatalf("diagnosis missing: kind=%q mismatches=%d", mle.Kind, len(mle.Mismatches))
	}
	text := mle.Error()
	for _, want := range []string{"spec.vpcId", "(line 7)", "write the literal as is", "planton explain AwsSecurityGroup.spec.vpcId"} {
		if !strings.Contains(text, want) {
			t.Errorf("Error() missing %q:\n%s", want, text)
		}
	}
	// The parser's original error stays reachable for callers that need it.
	if mle.Err == nil {
		t.Error("original parser error must be preserved")
	}
}

// TestLoadManifestBytesKeepsParserErrorWhenUndiagnosed: value-format
// failures inside legal structure belong to protojson; the error text must
// remain the parser's, never a guess.
func TestLoadManifestBytesKeepsParserErrorWhenUndiagnosed(t *testing.T) {
	manifest := `apiVersion: aws.planton.dev/v1alpha1
kind: AwsVpc
metadata:
  name: probe
spec:
  region: us-east-1
  ipv4NetmaskLength: abc
`
	_, err := LoadManifestBytes([]byte(manifest), "probe.yaml")
	if err == nil {
		t.Fatal("expected load failure")
	}
	mle, ok := err.(*ManifestLoadError)
	if !ok {
		t.Fatalf("expected ManifestLoadError, got %T", err)
	}
	if len(mle.Mismatches) != 0 {
		t.Fatalf("coercion failure must not be diagnosed: %+v", mle.Mismatches)
	}
	if mle.Error() != mle.Err.Error() {
		t.Error("undiagnosed error text must be the parser's own")
	}
}

func TestLoadManifestBytesValid(t *testing.T) {
	manifest := `apiVersion: aws.planton.dev/v1alpha1
kind: AwsVpc
metadata:
  name: probe
spec:
  region: us-east-1
  cidrBlock: 10.0.0.0/16
`
	msg, err := LoadManifestBytes([]byte(manifest), "probe.yaml")
	if err != nil {
		t.Fatalf("valid manifest failed: %v", err)
	}
	if msg == nil {
		t.Fatal("nil message for valid manifest")
	}
}

// TestLoadManifestBytesTakesKubernetesSpelling: a manifest written the way
// Kubernetes writes it -- a number for an IntOrString port, a bare name for
// a reference -- loads into the kind's proto shape.
func TestLoadManifestBytesTakesKubernetesSpelling(t *testing.T) {
	manifest := `apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesDeployment
metadata:
  name: probe
spec:
  container:
    app:
      image:
        repo: ghcr.io/acme/api
        tag: v1.0.0
      livenessProbe:
        httpGet:
          port: 8080
  pod:
    serviceAccount: api
    imagePullSecrets: [regcred]
`
	msg, err := LoadManifestBytes([]byte(manifest), "probe.yaml")
	if err != nil {
		t.Fatalf("kubernetes spelling failed to load: %v", err)
	}
	deployment, ok := msg.(*kubernetesdeploymentv1alpha1.KubernetesDeployment)
	if !ok {
		t.Fatalf("expected KubernetesDeployment, got %T", msg)
	}
	spec := deployment.GetSpec()
	if got := spec.GetContainer().GetApp().GetLivenessProbe().GetHttpGet().GetPort(); got != "8080" {
		t.Errorf("probe port = %q, want \"8080\"", got)
	}
	if got := spec.GetPod().GetServiceAccount().GetValue(); got != "api" {
		t.Errorf("serviceAccount = %q, want \"api\"", got)
	}
	if secrets := spec.GetPod().GetImagePullSecrets(); len(secrets) != 1 || secrets[0].GetValue() != "regcred" {
		t.Errorf("imagePullSecrets = %v, want [{value: regcred}]", secrets)
	}
}
