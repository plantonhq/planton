package module

import (
	"reflect"
	"testing"

	"github.com/plantonhq/planton/catalog/kubernetes"
	kuberneteslokiv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesloki/v1alpha1"
	"google.golang.org/protobuf/proto"
)

// Loki's resources and tolerations are Kubernetes' own types: every
// resource name the manifest sets (a GPU, ephemeral-storage) and every
// toleration field reach the chart as Kubernetes spells them. The
// OpenTofu twin passes the same fields through from its tfvars.
func TestResourcesAndTolerationsReachTheChartAsKubernetesSpellsThem(t *testing.T) {
	locals := canaryLocals(nil)
	locals.Spec.Mode = &kuberneteslokiv1alpha1.KubernetesLokiSpec_Monolithic{
		Monolithic: &kuberneteslokiv1alpha1.KubernetesLokiMonolithic{
			Resources: &kubernetes.KubernetesCoreV1ApiResourceRequirements{
				Requests: map[string]string{"cpu": "500m", "ephemeral-storage": "2Gi"},
				Limits:   map[string]string{"memory": "4Gi", "nvidia.com/gpu": "1"},
			},
		},
	}
	locals.Spec.Scheduling = &kuberneteslokiv1alpha1.KubernetesLokiScheduling{
		Tolerations: []*kubernetes.KubernetesCoreV1ApiToleration{
			{Key: "dedicated", Operator: proto.String("Equal"), Value: "logs", Effect: proto.String("NoSchedule")},
		},
	}
	values, err := buildHelmValues(locals)
	if err != nil {
		t.Fatalf("buildHelmValues: %v", err)
	}
	wantResources := map[string]interface{}{
		"requests": map[string]interface{}{"cpu": "500m", "ephemeral-storage": "2Gi"},
		"limits":   map[string]interface{}{"memory": "4Gi", "nvidia.com/gpu": "1"},
	}
	if got := values["singleBinary"].(map[string]interface{})["resources"]; !reflect.DeepEqual(got, wantResources) {
		t.Errorf("singleBinary.resources = %v, want %v", got, wantResources)
	}
	wantTolerations := []interface{}{map[string]interface{}{
		"key": "dedicated", "operator": "Equal", "value": "logs", "effect": "NoSchedule",
	}}
	if got := values["defaults"].(map[string]interface{})["tolerations"]; !reflect.DeepEqual(got, wantTolerations) {
		t.Errorf("defaults.tolerations = %#v, want %#v", got, wantTolerations)
	}
}
