package module

import (
	"fmt"

	kubernetesprovider "github.com/plantonhq/planton/catalog/kubernetes"
)

// imageBlock renders a ContainerImage override into the chart's per-
// component image shape ({repository, tag} — the chart's images are the
// COMBINED form: the repository value may carry a registry host). Nil
// when nothing is declared. Pull secrets are collected separately into
// the chart's global imagePullSecrets list.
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

// joinHostPort renders the chart's REQUIRED connectAddr form (host:port —
// its env template parses SQL_HOST/SQL_PORT out of it).
func joinHostPort(host string, port int32) string {
	return fmt.Sprintf("%s:%d", host, port)
}

// mergeInto copies every entry of src into dst (shallow — used for the
// per-component scheduling blocks).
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
