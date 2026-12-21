package module

import (
	"reflect"
	"testing"

	kubernetes "github.com/plantonhq/planton/catalog/kubernetes"
)

// The Tempo container takes Kubernetes' own ResourceRequirements, so every
// resource name the user sets (a GPU, ephemeral storage) reaches the chart
// values; the OpenTofu twin passes the same maps through (locals.tf
// tempo_resources).
func TestEveryResourceNameReachesTheTempoContainer(t *testing.T) {
	locals := r2Locals("default", "secret")
	locals.Spec.Resources = &kubernetes.KubernetesCoreV1ApiResourceRequirements{
		Requests: map[string]string{"cpu": "500m", "ephemeral-storage": "2Gi"},
		Limits:   map[string]string{"memory": "2Gi", "nvidia.com/gpu": "1"},
	}
	values := renderTempo(t, locals)
	want := map[string]interface{}{
		"requests": map[string]interface{}{"cpu": "500m", "ephemeral-storage": "2Gi"},
		"limits":   map[string]interface{}{"memory": "2Gi", "nvidia.com/gpu": "1"},
	}
	if got := values["tempo"].(map[string]interface{})["resources"]; !reflect.DeepEqual(got, want) {
		t.Fatalf("tempo.resources = %#v, want %#v", got, want)
	}
}
