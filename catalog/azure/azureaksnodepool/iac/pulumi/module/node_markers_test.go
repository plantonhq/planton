package module

import (
	"reflect"
	"testing"

	azureaksnodepoolv1alpha1 "github.com/plantonhq/planton/catalog/azure/azureaksnodepool/v1alpha1"
)

// AKS's Spot markers are sent by the module on a Spot pool, beside the spec's
// own taints and labels and never twice, so the plan after a deploy is empty.
func TestSpotMarkers(t *testing.T) {
	spot := azureaksnodepoolv1alpha1.AzureAksNodePoolPriority_SPOT
	cases := []struct {
		name   string
		spec   *azureaksnodepoolv1alpha1.AzureAksNodePoolSpec
		taints []string
		labels map[string]string
	}{
		{
			name:   "a regular pool sends the spec as is",
			spec:   &azureaksnodepoolv1alpha1.AzureAksNodePoolSpec{NodeTaints: []string{"sku=gpu:NoSchedule"}, NodeLabels: map[string]string{"workload": "gpu"}},
			taints: []string{"sku=gpu:NoSchedule"},
			labels: map[string]string{"workload": "gpu"},
		},
		{
			name:   "a bare Spot pool sends both markers",
			spec:   &azureaksnodepoolv1alpha1.AzureAksNodePoolSpec{Priority: spot},
			taints: []string{spotMarkerTaint},
			labels: map[string]string{spotMarkerKey: "spot"},
		},
		{
			name:   "a Spot pool keeps its own taint and label, the markers after",
			spec:   &azureaksnodepoolv1alpha1.AzureAksNodePoolSpec{Priority: spot, NodeTaints: []string{"workload=batch:NoSchedule"}, NodeLabels: map[string]string{"workload": "batch"}},
			taints: []string{"workload=batch:NoSchedule", spotMarkerTaint},
			labels: map[string]string{"workload": "batch", spotMarkerKey: "spot"},
		},
		{
			name:   "a Spot pool that lists the taint sends it once",
			spec:   &azureaksnodepoolv1alpha1.AzureAksNodePoolSpec{Priority: spot, NodeTaints: []string{spotMarkerTaint, "workload=batch:NoSchedule"}},
			taints: []string{spotMarkerTaint, "workload=batch:NoSchedule"},
			labels: map[string]string{spotMarkerKey: "spot"},
		},
		{
			name:   "a Spot pool that lists the label sends it once",
			spec:   &azureaksnodepoolv1alpha1.AzureAksNodePoolSpec{Priority: spot, NodeLabels: map[string]string{spotMarkerKey: "spot"}},
			taints: []string{spotMarkerTaint},
			labels: map[string]string{spotMarkerKey: "spot"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := nodeTaints(c.spec); !reflect.DeepEqual(got, c.taints) {
				t.Errorf("nodeTaints = %v, want %v", got, c.taints)
			}
			if got := nodeLabels(c.spec); !reflect.DeepEqual(got, c.labels) {
				t.Errorf("nodeLabels = %v, want %v", got, c.labels)
			}
		})
	}
}

// nodeLabels never writes into the spec's own map.
func TestNodeLabelsLeavesSpecUntouched(t *testing.T) {
	spec := &azureaksnodepoolv1alpha1.AzureAksNodePoolSpec{
		Priority:   azureaksnodepoolv1alpha1.AzureAksNodePoolPriority_SPOT,
		NodeLabels: map[string]string{"workload": "batch"},
	}
	nodeLabels(spec)
	if _, ok := spec.NodeLabels[spotMarkerKey]; ok {
		t.Fatal("nodeLabels wrote the Spot label into the spec")
	}
}
