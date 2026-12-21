package protobufyaml

import (
	"strings"
	"testing"

	kubernetescertificatev1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetescertificate/v1alpha1"
	kubernetesdeploymentv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesdeployment/v1alpha1"
	gcpworkloadidentitypoolv1alpha1 "github.com/plantonhq/planton/catalog/gcp/gcpworkloadidentitypool/v1alpha1"
	"google.golang.org/protobuf/types/known/structpb"
)

// TestLoadYamlBytesTakesKubernetesSpelling loads manifests written the way
// Kubernetes writes them, against real catalog kinds so the descriptors
// carry the real field options.
func TestLoadYamlBytesTakesKubernetesSpelling(t *testing.T) {
	deployment := `kind: KubernetesDeployment
spec:
  container:
    app:
      livenessProbe:
        httpGet:
          port: 8080
      readiness_probe:
        tcp_socket:
          port: http
    sidecars:
      - name: proxy
        startupProbe:
          tcpSocket:
            port: 15021
  pod:
    serviceAccount: sa
    imagePullSecrets: [regcred, {value: other}, {valueFrom: {kind: KubernetesSecret, name: pull}}]
    terminationGracePeriodSeconds: 9007199254740993
`
	got := &kubernetesdeploymentv1alpha1.KubernetesDeployment{}
	if err := LoadYamlBytes([]byte(deployment), got); err != nil {
		t.Fatalf("load: %v", err)
	}
	container, pod := got.GetSpec().GetContainer(), got.GetSpec().GetPod()
	checks := []struct{ name, got, want string }{
		{"number on a singular IntOrString", container.GetApp().GetLivenessProbe().GetHttpGet().GetPort(), "8080"},
		{"name on an IntOrString, proto-name keys", container.GetApp().GetReadinessProbe().GetTcpSocket().GetPort(), "http"},
		{"number inside a list element", container.GetSidecars()[0].GetStartupProbe().GetTcpSocket().GetPort(), "15021"},
		{"bare name on a singular reference", pod.GetServiceAccount().GetValue(), "sa"},
		{"bare name as a list element", pod.GetImagePullSecrets()[0].GetValue(), "regcred"},
		{"{value: ...} unchanged", pod.GetImagePullSecrets()[1].GetValue(), "other"},
		{"{valueFrom: ...} unchanged", pod.GetImagePullSecrets()[2].GetValueFrom().GetName(), "pull"},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, c.got, c.want)
		}
	}
	if seconds := pod.GetTerminationGracePeriodSeconds(); seconds != 9007199254740993 {
		t.Errorf("int64 above 2^53 lost digits: got %d", seconds)
	}
}

func TestLoadYamlBytesWrapsReferenceInOneofMemberAndMapValue(t *testing.T) {
	certificate := `kind: KubernetesCertificate
spec:
  issuerRef:
    clusterIssuer:
      name: letsencrypt
`
	cert := &kubernetescertificatev1alpha1.KubernetesCertificate{}
	if err := LoadYamlBytes([]byte(certificate), cert); err != nil {
		t.Fatalf("load certificate: %v", err)
	}
	if got := cert.GetSpec().GetIssuerRef().GetClusterIssuer().GetName().GetValue(); got != "letsencrypt" {
		t.Errorf("oneof member reference: got %q", got)
	}

	pool := `kind: GcpWorkloadIdentityPool
spec:
  inlineCertificateIssuanceConfig:
    caPools:
      us-central1: projects/p/locations/us-central1/caPools/pool
`
	identityPool := &gcpworkloadidentitypoolv1alpha1.GcpWorkloadIdentityPool{}
	if err := LoadYamlBytes([]byte(pool), identityPool); err != nil {
		t.Fatalf("load pool: %v", err)
	}
	caPools := identityPool.GetSpec().GetInlineCertificateIssuanceConfig().GetCaPools()
	if got := caPools["us-central1"].GetValue(); got != "projects/p/locations/us-central1/caPools/pool" {
		t.Errorf("map value reference: got %q", got)
	}
}

// TestLoadYamlBytesStillRefuses: the rewrite accepts only Kubernetes' two
// spellings; everything else stays protojson's to refuse.
func TestLoadYamlBytesStillRefuses(t *testing.T) {
	cases := []struct{ name, manifest, wantErr string }{
		{"fraction on an IntOrString", "spec:\n  container:\n    app:\n      livenessProbe:\n        httpGet:\n          port: 80.5\n", "port"},
		{"number on an unmarked string", "spec:\n  container:\n    app:\n      livenessProbe:\n        httpGet:\n          host: 10\n", "host"},
		{"number on a reference", "spec:\n  pod:\n    serviceAccount: 12\n", "unexpected token 12"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := LoadYamlBytes([]byte(c.manifest), &kubernetesdeploymentv1alpha1.KubernetesDeployment{})
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("want protojson's refusal naming %q, got %v", c.wantErr, err)
			}
		})
	}
}

// TestNormalizeKubernetesSpellingLeavesWellKnownTypesAlone: protobuf's own
// types keep their JSON forms byte for byte.
func TestNormalizeKubernetesSpellingLeavesWellKnownTypesAlone(t *testing.T) {
	input := []byte(`{"fields":{"port":8080,"name":"bare"}}`)
	got, err := NormalizeKubernetesSpelling(input, (&structpb.Struct{}).ProtoReflect().Descriptor())
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if string(got) != string(input) {
		t.Errorf("well-known type rewritten: %s", got)
	}
}
