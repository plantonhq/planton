package module

import (
	"reflect"
	"testing"

	kubernetes "github.com/plantonhq/planton/catalog/kubernetes"
	kubernetestektonv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetestekton/v1alpha1"
	"google.golang.org/protobuf/proto"
)

// Tekton reads its CloudEvents sink from the config-events ConfigMap, whose
// `sink` supersedes config-defaults' deprecated default-cloud-events-sink; a
// sink written only to the old key stops reaching Tekton once the key is
// removed upstream. The TektonConfig carries the ConfigMap's data through
// spec.pipeline.options.configMaps, which the operator merges into the
// ConfigMap it installs. The Terraform module renders the same block
// (iac/tf/locals.tf pipeline_block_full).

func TestPipelineBody_SinkLandsInConfigEventsNotConfigDefaults(t *testing.T) {
	sink := "http://receiver.ci.svc.cluster.local/events"
	body := pipelineBody(&kubernetestektonv1alpha1.KubernetesTektonPipeline{CloudEventsSinkUrl: sink})

	if got, ok := body["default-cloud-events-sink"]; ok {
		t.Fatalf("pipeline body writes the deprecated config-defaults key default-cloud-events-sink = %v", got)
	}
	want := map[string]interface{}{
		"configMaps": map[string]interface{}{
			"config-events": map[string]interface{}{
				"data": map[string]interface{}{
					"sink":    sink,
					"formats": "tektonv1",
				},
			},
		},
	}
	if got := body["options"]; !reflect.DeepEqual(got, want) {
		t.Fatalf("pipeline options = %#v, want %#v", got, want)
	}
}

func TestPipelineBody_NoSinkRendersNoOptions(t *testing.T) {
	beta := "beta"
	body := pipelineBody(&kubernetestektonv1alpha1.KubernetesTektonPipeline{EnableApiFields: &beta})
	if got, ok := body["options"]; ok {
		t.Fatalf("pipeline body without a sink rendered options = %#v", got)
	}
}

// Placement tolerations reach the TektonConfig in Kubernetes' own keys,
// tolerationSeconds included, exactly as the Terraform module renders them
// (iac/tf/locals.tf placement_tolerations).
func TestPlacementBody_TolerationsKeepKubernetesKeys(t *testing.T) {
	seconds := int64(300)
	body, err := placementBody(&kubernetestektonv1alpha1.KubernetesTektonPlacement{
		Tolerations: []*kubernetes.KubernetesCoreV1ApiToleration{{
			Key:               "dedicated",
			Operator:          proto.String("Equal"),
			Value:             "ci",
			Effect:            proto.String("NoExecute"),
			TolerationSeconds: &seconds,
		}},
	})
	if err != nil {
		t.Fatalf("placementBody: %v", err)
	}
	want := []interface{}{map[string]interface{}{
		"key": "dedicated", "operator": "Equal", "value": "ci", "effect": "NoExecute",
		"tolerationSeconds": float64(300),
	}}
	if got := body["tolerations"]; !reflect.DeepEqual(got, want) {
		t.Fatalf("tolerations = %#v, want %#v", got, want)
	}
}
