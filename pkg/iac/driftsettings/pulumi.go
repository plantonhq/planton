package driftsettings

import (
	"sort"
	"strings"

	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/common/resource/sig"
)

// PulumiState is one side of a Pulumi refresh step: the resource's inputs (what the program set,
// as the provider reads them back) and its outputs (everything the provider reports).
type PulumiState struct {
	Inputs  map[string]interface{}
	Outputs map[string]interface{}
}

// PulumiDiffPaths are the paths a refresh step says differ: the provider's detailed paths when it
// names them, else the changed top-level keys, sorted. The engine's own bookkeeping ("__defaults")
// is not a setting.
func PulumiDiffPaths(detailed []string, diffs []string) []string {
	paths := diffs
	if len(detailed) > 0 {
		paths = detailed
	}
	kept := make([]string, 0, len(paths))
	for _, path := range paths {
		if !strings.HasPrefix(path, "__") {
			kept = append(kept, path)
		}
	}
	sort.Strings(kept)
	return kept
}

// PulumiSettingPaths keeps the paths that are settings: those the recorded or the refreshed
// inputs hold, at the path's full depth (resource.ParsePropertyPath, so a key such as
// metadata.labels["app.kubernetes.io/name"] or an index [2] is one step). A bridged provider
// extracts inputs by the provider's schema, so a value only the provider computes is in neither
// side's inputs and is never a setting. A path that can't be parsed is not a setting.
func PulumiSettingPaths(paths []string, recorded, refreshed PulumiState) []string {
	var kept []string
	for _, path := range paths {
		parsed, err := resource.ParsePropertyPath(path)
		if err != nil {
			continue
		}
		if _, held := valueAt(recorded.Inputs, parsed); held {
			kept = append(kept, path)
			continue
		}
		if _, held := valueAt(refreshed.Inputs, parsed); held {
			kept = append(kept, path)
		}
	}
	return kept
}

// PulumiValues are a setting's two values: each side's inputs, else its outputs. The recorded
// side's outputs are the value right after the apply, so a value the refresh adds to the inputs
// (a default the provider filled in) compares with what the apply left, never with nothing.
// A value under a secret marker is the marker itself, so the caller reports it hidden.
func PulumiValues(path string, recorded, refreshed PulumiState) (applied, inCloud interface{}) {
	parsed, err := resource.ParsePropertyPath(path)
	if err != nil {
		return nil, nil
	}
	return sideValue(recorded, parsed), sideValue(refreshed, parsed)
}

func sideValue(state PulumiState, path resource.PropertyPath) interface{} {
	if value, ok := valueAt(state.Inputs, path); ok {
		return value
	}
	value, _ := valueAt(state.Outputs, path)
	return value
}

// valueAt walks a parsed property path through decoded event values. A secret marker on the way
// stands for everything beneath it: the path is held, and its value is the marker.
func valueAt(values map[string]interface{}, path resource.PropertyPath) (interface{}, bool) {
	var current interface{} = values
	for _, step := range path {
		if IsPulumiSecret(current) {
			return current, true
		}
		switch key := step.(type) {
		case string:
			object, ok := current.(map[string]interface{})
			if !ok {
				return nil, false
			}
			if current, ok = object[key]; !ok {
				return nil, false
			}
		case int:
			list, ok := current.([]interface{})
			if !ok || key < 0 || key >= len(list) {
				return nil, false
			}
			current = list[key]
		default:
			return nil, false
		}
	}
	return current, true
}

// IsPulumiSecret reports whether a decoded value is Pulumi's secret marker: the engine replaces
// a secret's content with it in every event.
func IsPulumiSecret(value interface{}) bool {
	object, ok := value.(map[string]interface{})
	return ok && object[sig.Key] == sig.Secret
}
