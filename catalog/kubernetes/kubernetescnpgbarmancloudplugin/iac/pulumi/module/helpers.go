package module

import "strings"

// splitImageRepository splits a combined image reference
// ("registry/path/name") into the chart's SPLIT shape (`image.registry` +
// `image.repository`) on the container-runtime rule: the first path segment
// is a registry only when it carries a dot or a colon or is "localhost";
// otherwise the whole value is the repository and the chart's default
// registry stays in force. Mapping a combined reference verbatim onto a
// split-shaped chart renders "<default-registry>/<mirror>/..." -- an
// ImagePullBackOff identical on both engines that no parity review can
// see; only the chart's pod template shows the shape.
func splitImageRepository(combined string) (registry, repository string) {
	first, rest, found := strings.Cut(combined, "/")
	if !found {
		return "", combined
	}
	if strings.ContainsAny(first, ".:") || first == "localhost" {
		return first, rest
	}
	return "", combined
}

// imageMap renders a typed image override into the chart's split image
// block. Only the halves that are set render -- an empty tag keeps the
// chart's appVersion default, an unset registry keeps the chart's default
// registry (ghcr.io for both plugin images at the pin).
func imageMap(repository, tag string) map[string]interface{} {
	image := map[string]interface{}{}
	if repository != "" {
		registry, repo := splitImageRepository(repository)
		if registry != "" {
			image["registry"] = registry
		}
		image["repository"] = repo
	}
	if tag != "" {
		image["tag"] = tag
	}
	if len(image) == 0 {
		return nil
	}
	return image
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
