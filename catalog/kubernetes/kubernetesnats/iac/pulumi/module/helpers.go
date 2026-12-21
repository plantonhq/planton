package module

import (
	kubernetesprovider "github.com/plantonhq/planton/catalog/kubernetes"
)

// imageBlock renders a ContainerImage override into the chart's per-
// container image shape. The chart splits registry from repository
// internally; a repository value carrying a registry host works as-is
// (the chart prepends its registry value only when one is set), so the
// COMBINED repo form maps onto {repository, tag} directly. Nil when
// nothing is declared. Pull secrets are collected separately into the
// chart's global pullSecretNames list.
func imageBlock(img *kubernetesprovider.ContainerImage) map[string]interface{} {
	if img == nil || (img.GetRepo() == "" && img.GetTag() == "") {
		return nil
	}
	block := map[string]interface{}{}
	if img.GetRepo() != "" {
		block["repository"] = img.GetRepo()
	}
	if img.GetTag() != "" {
		block["tag"] = img.GetTag()
	}
	return block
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

// stringsToInterface converts a []string into the []interface{} YAML
// rendering expects.
func stringsToInterface(in []string) []interface{} {
	out := make([]interface{}, 0, len(in))
	for _, v := range in {
		out = append(out, v)
	}
	return out
}
