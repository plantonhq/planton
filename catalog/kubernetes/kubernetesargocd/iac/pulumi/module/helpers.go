package module

import (
	"github.com/pkg/errors"
	kubernetesargocdv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesargocd/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/specprojection"
)

// autoscalingBlock renders an autoscaling message into the chart's
// autoscaling shape — nil when autoscaling is not enabled, so the caller
// falls back to plain replicas (the HPA owns the count when enabled).
func autoscalingBlock(a *kubernetesargocdv1alpha1.KubernetesArgocdAutoscaling) map[string]interface{} {
	if a == nil || !a.GetEnabled() {
		return nil
	}
	minReplicas := 1
	if a.MinReplicas != nil {
		minReplicas = int(a.GetMinReplicas())
	}
	maxReplicas := 5
	if a.MaxReplicas != nil {
		maxReplicas = int(a.GetMaxReplicas())
	}
	return map[string]interface{}{
		"enabled":     true,
		"minReplicas": minReplicas,
		"maxReplicas": maxReplicas,
	}
}

// toggleableBlock renders a {enabled, resources} component. Only declared
// knobs render — the chart's own defaults (notifications/dex on, commit
// server off) stay authoritative when the block is empty.
func toggleableBlock(c *kubernetesargocdv1alpha1.KubernetesArgocdToggleableComponent) (map[string]interface{}, error) {
	block := map[string]interface{}{}
	if c == nil {
		return block, nil
	}
	if c.Enabled != nil {
		block["enabled"] = c.GetEnabled()
	}
	resources, err := specprojection.KubernetesValue(c.GetResources())
	if err != nil {
		return nil, errors.Wrap(err, "render resources")
	}
	if resources != nil {
		block["resources"] = resources
	}
	return block, nil
}

// mergeInto copies every entry of src into dst (shallow — used for the
// per-component metrics pair).
func mergeInto(dst, src map[string]interface{}) {
	for k, v := range src {
		dst[k] = v
	}
}

// mergeMaps deep-merges b over a with Helm's `-f` semantics: nested maps
// merge recursively with b winning per key; everything else (scalars,
// lists) is replaced by b's value.
func mergeMaps(a, b map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(a))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		if bChild, ok := v.(map[string]interface{}); ok {
			if aChild, ok := out[k].(map[string]interface{}); ok {
				out[k] = mergeMaps(aChild, bChild)
				continue
			}
		}
		out[k] = v
	}
	return out
}

// stringMapToInterface converts a map[string]string into the
// map[string]interface{} YAML rendering expects.
func stringMapToInterface(in map[string]string) map[string]interface{} {
	out := make(map[string]interface{}, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
