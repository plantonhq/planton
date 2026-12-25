package importsettle

import (
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

// kubectlManifestSettings are a kubectl_manifest's apply options: they live
// only in the configuration and the state, never on the cluster, so the
// importer can only write their schema defaults. They are the provider import
// catalog's config_only_attributes for the type, and that catalog's
// conformance test fails when the two lists differ.
var kubectlManifestSettings = []string{
	"server_side_apply",
	"force_conflicts",
	"force_new",
	"apply_only",
	"wait",
	"wait_for",
	"wait_for_rollout",
	"validate_schema",
	"field_manager",
	"upgrade_api_version",
	"override_namespace",
	"sensitive_fields",
	"ignore_fields",
	"delete_cascade",
	"timeouts",
	"show_drift_values",
	"drift_engine",
	"mask_paths",
}

// kubectlImporterWrote recognises the yaml_body the importer wrote: it keeps
// the live object's metadata.managedFields and status, and a configured
// manifest carries neither (the API server refuses managedFields in an
// apply, and no module renders a status).
func kubectlImporterWrote(imported map[string]any) bool {
	live, ok := decodeManifest(imported["yaml_body"])
	if !ok {
		return false
	}
	if _, hasStatus := live["status"]; hasStatus {
		return true
	}
	metadata, _ := live["metadata"].(map[string]any)
	managed, _ := metadata["managedFields"].([]any)
	return len(managed) > 0
}

// kubectlLiveHoldsManifest says whether the imported live object holds every
// field the planned manifest sets, with the same value, after the planned
// override_namespace is applied as the provider applies it.
//
// It follows the provider's own drift check (kubernetes/drift.go, leafEqual:
// strings compare with surrounding space trimmed, other values deeply, an
// integer never equal to a float) and is stricter in one place on purpose. The
// provider treats a key or list item only the configuration has as no drift.
// Recording the configured manifest over such a gap would make every later
// plan read "no changes" for a field the cluster never received, so here it is
// a mismatch, and the live object stays in the state for the plan to show.
func kubectlLiveHoldsManifest(planned, imported map[string]any) bool {
	desired, ok := decodeManifest(planned["yaml_body"])
	if !ok {
		return false
	}
	live, ok := decodeManifest(imported["yaml_body"])
	if !ok {
		return false
	}
	if namespace, _ := planned["override_namespace"].(string); namespace != "" {
		metadata, _ := desired["metadata"].(map[string]any)
		if metadata == nil {
			metadata = map[string]any{}
			desired["metadata"] = metadata
		}
		metadata["namespace"] = namespace
	}
	return holds(desired, live, nil)
}

// holds reports whether live holds what desired sets. path names where the
// comparison stands, a list item written as "[]".
func holds(desired, live any, path []string) bool {
	switch want := desired.(type) {
	case nil:
		return live == nil
	case map[string]any:
		got, ok := live.(map[string]any)
		if !ok {
			return len(want) == 0 && live == nil
		}
		for key, value := range want {
			child := append(path[:len(path):len(path)], key)
			found, present := got[key]
			if !present {
				if absentMeansSame(value, child) {
					continue
				}
				return false
			}
			if !holds(value, found, child) {
				return false
			}
		}
		return true
	case []any:
		got, ok := live.([]any)
		if !ok {
			return len(want) == 0 && live == nil
		}
		if len(want) != len(got) {
			return false
		}
		child := append(path[:len(path):len(path)], "[]")
		for i := range want {
			if !holds(want[i], got[i], child) {
				return false
			}
		}
		return true
	case string:
		got, ok := live.(string)
		return ok && strings.TrimSpace(want) == strings.TrimSpace(got)
	default:
		return reflect.DeepEqual(desired, live)
	}
}

// absentMeansSame says whether a configured value the live object doesn't
// carry still describes it: a null or an empty map or list sets nothing, and
// a false at a path the API server drops when false (omittedWhenFalse) is
// what the absent field means.
func absentMeansSame(value any, path []string) bool {
	switch v := value.(type) {
	case nil:
		return true
	case map[string]any:
		return len(v) == 0
	case []any:
		return len(v) == 0
	case bool:
		return !v && omittedWhenFalse(path)
	}
	return false
}

// omittedWhenFalse names the fields whose Kubernetes type is a plain bool
// tagged omitempty, so the API server stores a false as no field at all, and
// a module that writes the false (to take the field back, under
// force_conflicts, from anyone who set it by hand) never finds it on the live
// object. A pointer field is never listed: its explicit false is stored, and
// an absent one can mean another default.
//   - VolumeMount.ReadOnly, in a container, an init container or an
//     ephemeral container, wherever the pod spec sits;
//   - PersistentVolumeClaimVolumeSource.ReadOnly, in a pod's volumes.
func omittedWhenFalse(path []string) bool {
	n := len(path)
	if n < 4 || path[n-1] != "readOnly" {
		return false
	}
	if n >= 5 && path[n-2] == "[]" && path[n-3] == "volumeMounts" && path[n-4] == "[]" {
		switch path[n-5] {
		case "containers", "initContainers", "ephemeralContainers":
			return true
		}
	}
	return path[n-2] == "persistentVolumeClaim" && path[n-3] == "[]" && path[n-4] == "volumes"
}

// decodeManifest reads one YAML document into a map, as the provider reads
// yaml_body; false when the value is not a string or not a mapping.
func decodeManifest(value any) (map[string]any, bool) {
	text, ok := value.(string)
	if !ok || text == "" {
		return nil, false
	}
	var document map[string]any
	if err := yaml.Unmarshal([]byte(text), &document); err != nil || document == nil {
		return nil, false
	}
	return document, true
}
