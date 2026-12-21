package module

import (
	"reflect"
	"testing"

	"github.com/plantonhq/planton/catalog/kubernetes"
	kubernetesopenbaov1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesopenbao/v1alpha1"
	"google.golang.org/protobuf/proto"
)

// The server's resources and tolerations are Kubernetes' own types: every
// resource name the manifest sets (a GPU, ephemeral-storage) and every
// toleration field reach the chart as Kubernetes spells them. The OpenTofu
// twin passes the same fields through from its tfvars.
func TestRender_ServerResourcesAndTolerationsReachTheChartAsKubernetesSpellsThem(t *testing.T) {
	locals := localsFor(&kubernetesopenbaov1alpha1.KubernetesOpenBaoSpec{
		Server: &kubernetesopenbaov1alpha1.KubernetesOpenBaoServer{
			Resources: &kubernetes.KubernetesCoreV1ApiResourceRequirements{
				Requests: map[string]string{"cpu": "250m", "ephemeral-storage": "1Gi"},
				Limits:   map[string]string{"memory": "512Mi", "nvidia.com/gpu": "1"},
			},
			Scheduling: &kubernetesopenbaov1alpha1.KubernetesOpenBaoScheduling{
				Tolerations: []*kubernetes.KubernetesCoreV1ApiToleration{
					{Key: "dedicated", Operator: proto.String("Exists"), Effect: proto.String("NoSchedule")},
				},
			},
		},
	})
	server := serverValues(t, locals)
	wantResources := map[string]interface{}{
		"requests": map[string]interface{}{"cpu": "250m", "ephemeral-storage": "1Gi"},
		"limits":   map[string]interface{}{"memory": "512Mi", "nvidia.com/gpu": "1"},
	}
	if !reflect.DeepEqual(server["resources"], wantResources) {
		t.Fatalf("server.resources = %#v, want %#v", server["resources"], wantResources)
	}
	wantTolerations := []interface{}{map[string]interface{}{"key": "dedicated", "operator": "Exists", "effect": "NoSchedule"}}
	if !reflect.DeepEqual(server["tolerations"], wantTolerations) {
		t.Fatalf("server.tolerations = %#v, want %#v", server["tolerations"], wantTolerations)
	}
}
