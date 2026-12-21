package workload

import (
	"strings"
	"testing"

	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/kuberneteslabelkeys"
)

func externalPod() *kubernetesv1.WorkloadPod {
	return &kubernetesv1.WorkloadPod{SecretDelivery: &kubernetesv1.WorkloadSecretDelivery{
		Method: &kubernetesv1.WorkloadSecretDelivery_ExternalSecret{ExternalSecret: &kubernetesv1.WorkloadSecretDeliveryExternalSecret{
			Store: &kubernetesv1.KubernetesExternalSecretStoreRef{StoreType: &kubernetesv1.KubernetesExternalSecretStoreRef_ClusterSecretStore{
				ClusterSecretStore: &kubernetesv1.KubernetesExternalSecretClusterSecretStoreRef{Name: lit("team-vault")},
			}},
			RefreshInterval: ptr("15m"),
		}},
	}}
}

func remoteSecret(name, key, property string) *kubernetesv1.SecretEnvVar {
	return &kubernetesv1.SecretEnvVar{Name: name, Source: &kubernetesv1.SecretEnvVar_RemoteRef{
		RemoteRef: &kubernetesv1.SecretEnvRemoteRef{Key: key, Property: property},
	}}
}

func valueSecret(name, value string) *kubernetesv1.SecretEnvVar {
	return &kubernetesv1.SecretEnvVar{Name: name, Source: &kubernetesv1.SecretEnvVar_Value{Value: value}}
}

func containerWith(secrets ...*kubernetesv1.SecretEnvVar) *kubernetesv1.WorkloadContainer {
	return &kubernetesv1.WorkloadContainer{Env: &kubernetesv1.ContainerEnv{Secrets: secrets}}
}

// The names both engines create the satellite objects under, which the pod
// reads them by.
func TestNames(t *testing.T) {
	for _, c := range []struct{ got, want string }{
		{EnvSecretName("checkout", nil), "checkout-env-secrets"},
		{EnvSecretName("checkout", &kubernetesv1.WorkloadPod{}), "checkout-env-secrets"},
		{EnvSecretName("checkout", externalPod()), "checkout-env-external"},
		{ImagePullSecretName("checkout"), "checkout-image-pull"},
		{FormatSelector(SelectorLabels("checkout")), "app=checkout,planton.ai/name=checkout"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}

// The label keys are the ones the Kubernetes modules have always stamped.
func TestLabelKeysMatchTheModules(t *testing.T) {
	for _, c := range []struct{ here, modules string }{
		{LabelResource, kuberneteslabelkeys.Resource},
		{LabelResourceName, kuberneteslabelkeys.ResourceName},
		{LabelResourceKind, kuberneteslabelkeys.ResourceKind},
		{LabelResourceID, kuberneteslabelkeys.ResourceId},
		{LabelOrganization, kuberneteslabelkeys.Organization},
		{LabelEnvironment, kuberneteslabelkeys.Environment},
	} {
		if c.here != c.modules {
			t.Errorf("label key %q, modules stamp %q", c.here, c.modules)
		}
	}
}

func TestCollectLiteralEnvSecrets_OneMapAcrossContainers(t *testing.T) {
	got := CollectLiteralEnvSecrets(
		containerWith(valueSecret("A", "1"), valueSecret("EMPTY", ""), remoteSecret("R", "kv/r", "")),
		nil,
		containerWith(valueSecret("B", "2")),
	)
	assertJSON(t, "data", got, `{"A": "1", "B": "2"}`)
}

func TestCollectRemoteEnvSecrets_GathersEveryContainersLocatedSecretsInOrder(t *testing.T) {
	app := containerWith(remoteSecret("RATING_ENGINE_API_KEY", "planton--acme--env--prod--rating-engine-api-key", ""),
		&kubernetesv1.SecretEnvVar{Name: "TLS_KEY", Source: &kubernetesv1.SecretEnvVar_SecretRef{SecretRef: &kubernetesv1.KubernetesSecretKeyRef{Name: "tls", Key: "key"}}})
	sidecar := containerWith(remoteSecret("DB_PASSWORD", "kv/apps/checkout", "db_password"))
	got, err := CollectRemoteEnvSecrets(app, sidecar, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertJSON(t, "entries", got, `[
	  {"Name": "DB_PASSWORD", "Key": "kv/apps/checkout", "Property": "db_password"},
	  {"Name": "RATING_ENGINE_API_KEY", "Key": "planton--acme--env--prod--rating-engine-api-key", "Property": ""}
	]`)
	assertJSON(t, "ExternalSecret spec", EnvExternalSecretSpec("checkout-env-external", ExternalSecretDelivery(externalPod()), got), `{
	  "secretStoreRef": {"name": "team-vault", "kind": "ClusterSecretStore"},
	  "target": {"name": "checkout-env-external", "creationPolicy": "Owner"},
	  "refreshInterval": "15m",
	  "data": [
	    {"secretKey": "DB_PASSWORD", "remoteRef": {"key": "kv/apps/checkout", "property": "db_password"}},
	    {"secretKey": "RATING_ENGINE_API_KEY", "remoteRef": {"key": "planton--acme--env--prod--rating-engine-api-key"}}
	  ]
	}`)
}

// A value never reaches an ExternalSecret: an unresolved $secret/ reference
// and a literal are both refused, each saying what to do instead.
func TestCollectRemoteEnvSecrets_RefusesAValue(t *testing.T) {
	for value, says := range map[string]string{
		"$secret/@prod/rating-engine-api-key": "only Planton resolves",
		"s3cr3t":                              "deliver the workload's secrets as a Kubernetes Secret",
	} {
		_, err := CollectRemoteEnvSecrets(containerWith(valueSecret("RATING_ENGINE_API_KEY", value)))
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("value %q: got %v, want an error saying %q", value, err, says)
		}
	}
}

func TestImagePullSecretData(t *testing.T) {
	for name, pod := range map[string]*kubernetesv1.WorkloadPod{"nil pod": nil, "no registries": {}} {
		data, err := ImagePullSecretData(pod)
		if err != nil || data != nil {
			t.Errorf("%s: a pod that declares no registry gets no Secret, got %v, %v", name, data, err)
		}
	}
	data, err := ImagePullSecretData(&kubernetesv1.WorkloadPod{ImageRegistries: []*kubernetesv1.WorkloadImageRegistry{
		{Server: "ghcr.io", Username: "acme-pull-bot", Password: "resolved-token"},
		{Server: "quay.io", Username: "acme+robot", Password: "robot-token", Email: "ops@acme.io"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	doc, ok := data[ImagePullSecretDataKey]
	if !ok || len(data) != 1 {
		t.Fatalf("want exactly the %s key, got %v", ImagePullSecretDataKey, data)
	}
	for _, want := range []string{`"ghcr.io"`, `"quay.io"`, `"acme-pull-bot"`, `"ops@acme.io"`} {
		if !strings.Contains(doc, want) {
			t.Errorf("document must carry %s, got %s", want, doc)
		}
	}
	_, err = ImagePullSecretData(&kubernetesv1.WorkloadPod{ImageRegistries: []*kubernetesv1.WorkloadImageRegistry{
		{Server: "ghcr.io", Username: "a", Password: "p"}, {Server: "ghcr.io", Username: "b", Password: "p"},
	}})
	if err == nil || !strings.Contains(err.Error(), "one login per registry") {
		t.Errorf("a duplicate server must be refused, got %v", err)
	}
}
