package workloadpod

import (
	"strings"
	"testing"

	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
)

func externalPod() *kubernetesv1.WorkloadPod {
	return &kubernetesv1.WorkloadPod{SecretDelivery: &kubernetesv1.WorkloadSecretDelivery{
		Method: &kubernetesv1.WorkloadSecretDelivery_ExternalSecret{ExternalSecret: &kubernetesv1.WorkloadSecretDeliveryExternalSecret{}},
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

// The two deliveries name different Secrets, so switching a workload between
// them creates the new Secret beside the old one instead of handing one live
// Secret from the module to the operator.
func TestEnvSecretName_EachDeliveryNamesItsOwnSecret(t *testing.T) {
	if got := EnvSecretName("checkout", nil); got != "checkout-env-secrets" {
		t.Errorf("no pod: got %q", got)
	}
	if got := EnvSecretName("checkout", &kubernetesv1.WorkloadPod{}); got != "checkout-env-secrets" {
		t.Errorf("default delivery: got %q", got)
	}
	if got := EnvSecretName("checkout", externalPod()); got != "checkout-env-external" {
		t.Errorf("external delivery: got %q", got)
	}
}

// Every container's located secrets land in one sorted list -- app, sidecars and
// init containers share the one Secret -- and a secretRef is left to its own
// Secret, as in the default delivery.
func TestCollectRemoteEnvSecrets_GathersEveryContainersLocatedSecretsInOrder(t *testing.T) {
	app := containerWith(remoteSecret("RATING_ENGINE_API_KEY", "planton--acme--env--prod--rating-engine-api-key", ""),
		&kubernetesv1.SecretEnvVar{Name: "TLS_KEY", Source: &kubernetesv1.SecretEnvVar_SecretRef{SecretRef: &kubernetesv1.KubernetesSecretKeyRef{Name: "tls", Key: "key"}}})
	sidecar := containerWith(remoteSecret("DB_PASSWORD", "kv/apps/checkout", "db_password"))
	got, err := CollectRemoteEnvSecrets(app, sidecar, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []RemoteEnvSecret{
		{Name: "DB_PASSWORD", Key: "kv/apps/checkout", Property: "db_password"},
		{Name: "RATING_ENGINE_API_KEY", Key: "planton--acme--env--prod--rating-engine-api-key"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("entry %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

// A value never reaches an ExternalSecret: an unresolved $secret/ reference and
// a literal are both refused, each saying what to do instead.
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
