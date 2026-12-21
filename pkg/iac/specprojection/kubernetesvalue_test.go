package specprojection

import (
	"reflect"
	"testing"

	kubernetes "github.com/plantonhq/planton/catalog/kubernetes"
	"google.golang.org/protobuf/proto"
)

func TestKubernetesValue(t *testing.T) {
	t.Run("unset and empty leave the key out", func(t *testing.T) {
		var unset *kubernetes.KubernetesCoreV1ApiResourceRequirements
		if got, err := KubernetesValue(unset); err != nil || got != nil {
			t.Fatalf("unset: got %v, %v; want nil", got, err)
		}
		if got, err := KubernetesValue(&kubernetes.KubernetesCoreV1ApiResourceRequirements{}); err != nil || got != nil {
			t.Fatalf("empty: got %v, %v; want nil", got, err)
		}
	})
	t.Run("resources keep every resource Kubernetes takes", func(t *testing.T) {
		got, err := KubernetesValue(&kubernetes.KubernetesCoreV1ApiResourceRequirements{
			Limits:   map[string]string{"cpu": "1", "nvidia.com/gpu": "1"},
			Requests: map[string]string{"memory": "1Gi", "ephemeral-storage": "2Gi"},
		})
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]interface{}{
			"limits":   map[string]interface{}{"cpu": "1", "nvidia.com/gpu": "1"},
			"requests": map[string]interface{}{"memory": "1Gi", "ephemeral-storage": "2Gi"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})
}

func TestKubernetesValues(t *testing.T) {
	if got, err := KubernetesValues([]*kubernetes.KubernetesCoreV1ApiToleration(nil)); err != nil || got != nil {
		t.Fatalf("empty: got %v, %v; want nil", got, err)
	}
	got, err := KubernetesValues([]*kubernetes.KubernetesCoreV1ApiToleration{{
		Key:               "dedicated",
		Operator:          proto.String("Equal"),
		Value:             "gpu",
		Effect:            proto.String("NoExecute"),
		TolerationSeconds: proto.Int64(300),
	}})
	if err != nil {
		t.Fatal(err)
	}
	want := []interface{}{map[string]interface{}{
		"key": "dedicated", "operator": "Equal", "value": "gpu", "effect": "NoExecute",
		"tolerationSeconds": float64(300),
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}
