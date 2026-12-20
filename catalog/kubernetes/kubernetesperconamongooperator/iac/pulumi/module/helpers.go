package module

import (
	"github.com/plantonhq/planton/pkg/iac/specprojection"
	"google.golang.org/protobuf/proto"
)

// projected renders one of the spec's Kubernetes-typed messages (an exact
// core/v1 type, or a chart block shaped like one) under its JSON keys, the
// keys Kubernetes and the chart use: unset fields dropped, 64-bit integers
// as numbers, references resolved to their value. Returns nil for an unset
// or empty message, so the value is left to the chart. The Terraform
// module receives the same rendering in its tfvars and passes it through.
func projected(msg proto.Message) (map[string]interface{}, error) {
	if msg == nil || !msg.ProtoReflect().IsValid() {
		return nil, nil
	}
	out, err := specprojection.Project(msg, specprojection.JSONKeys)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// projectedList renders a repeated Kubernetes-typed field as the list the
// chart pipes into the pod spec. Returns nil for an empty list.
func projectedList[T proto.Message](items []T) ([]interface{}, error) {
	if len(items) == 0 {
		return nil, nil
	}
	out := make([]interface{}, 0, len(items))
	for _, item := range items {
		m, err := specprojection.Project(item, specprojection.JSONKeys)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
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
