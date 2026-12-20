package specprojection

import (
	"fmt"

	"github.com/plantonhq/planton/shared/options"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// IsManifestOnlyField reports whether a field is a word the manifest carries
// and no engine forwards -- `(dev.planton.shared.options.manifest_only)`. Such a
// field exists so an empty block can say what it means (a selector's
// `match_all`, an access config's `ephemeral`); the wire spells the same fact
// by the absence of the field's siblings. The projection drops it, and the
// Terraform variables generator declares no variable for it, so no engine
// ever receives the key -- the marker is honored here, never per module.
func IsManifestOnlyField(fd protoreflect.FieldDescriptor) bool {
	opts := fd.Options()
	if opts == nil {
		return false
	}
	v, ok := proto.GetExtension(opts, options.E_ManifestOnly).(bool)
	return ok && v
}

// KubernetesAPIPackage and KubernetesAPIPrefix are the exact Kubernetes
// library's naming contract (catalog/kubernetes/core_v1_api.proto): every
// message of that package named KubernetesAPIPrefix<X> is Kubernetes' own
// type X, field for field, its JSON keys Kubernetes' own. pkg/providerparity
// reads the same contract to measure those messages against Kubernetes'
// published API.
const (
	KubernetesAPIPackage = "dev.planton.kubernetes"
	KubernetesAPIPrefix  = "KubernetesCoreV1Api"
)

// IsKubernetesAPIMessage reports whether a message is one of Kubernetes' own
// types from the exact library. Every kind's projection renders such a
// message as Kubernetes writes it (its JSON keys, 64-bit integers as numbers,
// its markers honored), whatever key style the rest of the kind uses, so a
// module reads Kubernetes' own type in Kubernetes' own spelling and never
// re-spells it by hand.
func IsKubernetesAPIMessage(md protoreflect.MessageDescriptor) bool {
	name := string(md.Name())
	return len(name) > len(KubernetesAPIPrefix) && name[:len(KubernetesAPIPrefix)] == KubernetesAPIPrefix &&
		string(md.FullName()) == KubernetesAPIPackage+"."+name
}

// IsKubernetesIntOrStringField reports whether a string field carries
// `(dev.planton.shared.options.kubernetes_int_or_string)`: its upstream key is
// a Kubernetes IntOrString, so the projection writes an all-digit value as a
// number and anything else as a name.
func IsKubernetesIntOrStringField(fd protoreflect.FieldDescriptor) bool {
	opts := fd.Options()
	if opts == nil {
		return false
	}
	v, ok := proto.GetExtension(opts, options.E_KubernetesIntOrString).(bool)
	return ok && v
}

// IsKubernetesListValuedMapField reports whether a map field carries
// `(dev.planton.shared.options.kubernetes_list_valued_map)`: each value is a
// wrapper message around one repeated field, and the projection writes the
// bare list in the wrapper's place.
func IsKubernetesListValuedMapField(fd protoreflect.FieldDescriptor) bool {
	opts := fd.Options()
	if opts == nil {
		return false
	}
	v, ok := proto.GetExtension(opts, options.E_KubernetesListValuedMap).(bool)
	return ok && v
}

// IsKubernetesMapValuedMapField reports whether a map field carries
// `(dev.planton.shared.options.kubernetes_map_valued_map)`: each value is a
// wrapper message around one map field, and the projection writes the bare
// inner map in the wrapper's place.
func IsKubernetesMapValuedMapField(fd protoreflect.FieldDescriptor) bool {
	opts := fd.Options()
	if opts == nil {
		return false
	}
	v, ok := proto.GetExtension(opts, options.E_KubernetesMapValuedMap).(bool)
	return ok && v
}

// TypeRule defines how a specific proto message type is treated when a
// manifest is projected into an engine's input. Rules are registered once and
// consulted by the projection (Terraform tfvars and the Pulumi custom-resource
// helper alike) and by the Terraform variables.tf generator.
type TypeRule struct {
	// FlattenTo is the Terraform type this message should collapse to. When
	// set, the generators emit that type instead of recursing into the
	// message's fields, and the tfvars generator calls ExtractValue to produce
	// the value. Valid values: "string", "number", "bool", and "any" (for
	// free-form JSON well-known types passed through verbatim).
	// Empty string means "do not flatten, recurse normally."
	FlattenTo string

	// Skip means omit this field entirely from Terraform output. Use for
	// orchestrator-only fields that have no meaning in standalone TF modules.
	Skip bool

	// FlattenNote is one sentence variables.tf prints as a comment under a
	// flattened field's documentation. A wrapper's proto documentation
	// describes the wrapper (a value or a reference); the module sees only
	// the primitive FlattenTo names, and the note is what closes that gap
	// for whoever wires main.tf from the generated file. Empty means the
	// primitive needs no explanation (a JSON well-known type passed through
	// verbatim reads as the value it is).
	FlattenNote string

	// ExtractValue extracts the flattened primitive from a JSON-unmarshaled
	// value. Called by the tfvars generator when FlattenTo is set. Receives
	// the map[string]interface{} (or other JSON value) that protojson produced
	// for this message.
	//
	// For StringValueOrRef: the JSON is {"value": "..."} and ExtractValue
	// returns the string. When the oneof is value_from instead, the Planton
	// orchestrator resolves it before IaC runs, so only the value arm appears
	// in practice.
	ExtractValue func(jsonVal interface{}) (interface{}, error)
}

// DefaultRules returns the standard Planton type rules. Adding a new wrapper
// type means adding one entry here -- no generator code changes needed.
func DefaultRules() map[string]TypeRule {
	return map[string]TypeRule{
		// StringValueOrRef: proto oneof with {string value, ValueFromRef value_from}.
		// The value_from arm is a Planton orchestrator concept resolved before IaC
		// runs. TF modules should see a plain string.
		"dev.planton.shared.foreignkey.v1.StringValueOrRef": {
			FlattenTo:    "string",
			ExtractValue: extractStringValueOrRef,
			FlattenNote:  "Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.",
		},

		// ValueFromRef: Planton-internal reference type. Should never appear in
		// TF output (the orchestrator resolves it before IaC invocation).
		"dev.planton.shared.foreignkey.v1.ValueFromRef": {
			Skip: true,
		},

		// google.protobuf well-known JSON types represent free-form JSON. They
		// flatten to Terraform `any` and pass through verbatim as the nested
		// JSON value (object/array/scalar) that protojson produced -- NOT
		// recursing into the proto wrapper structure (whose `fields`/`values`
		// internals are not the user-facing shape). A TF module that targets a
		// JSON-string argument calls jsonencode() on the value; a module that
		// wants the structured object (e.g. a kubernetes_manifest free-form
		// field) passes it through directly.
		"google.protobuf.Struct": {
			FlattenTo:    "any",
			ExtractValue: extractJSONValue,
		},
		"google.protobuf.Value": {
			FlattenTo:    "any",
			ExtractValue: extractJSONValue,
		},
		"google.protobuf.ListValue": {
			FlattenTo:    "any",
			ExtractValue: extractJSONValue,
		},
	}
}

// extractStringValueOrRef extracts the "value" string from a StringValueOrRef
// JSON representation: {"value": "..."}.
//
// When the oneof is value_from, protojson emits {"valueFrom": {...}} instead.
// Since value_from is a Planton orchestrator concept resolved before IaC runs,
// encountering it here means the manifest was not pre-processed. We return an
// error in that case rather than silently producing wrong output.
func extractStringValueOrRef(jsonVal interface{}) (interface{}, error) {
	m, ok := jsonVal.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("StringValueOrRef: expected map, got %T", jsonVal)
	}

	if v, exists := m["value"]; exists {
		return v, nil
	}

	if _, exists := m["valueFrom"]; exists {
		return nil, fmt.Errorf("StringValueOrRef: valueFrom references must be " +
			"resolved by the orchestrator before IaC invocation")
	}

	// Empty StringValueOrRef (no oneof arm set) -- emit empty string.
	return "", nil
}

// extractJSONValue passes a google.protobuf.Struct/Value/ListValue through
// verbatim: protojson already rendered it as the natural JSON value (a nested
// object, array, or scalar), and the HCL writer emits those nested shapes
// directly. Returning the value unchanged preserves the free-form content
// faithfully (including user-defined keys, which must not be snake_cased), so
// the resulting tfvars carries a real object rather than a stringified blob.
func extractJSONValue(jsonVal interface{}) (interface{}, error) {
	return jsonVal, nil
}
