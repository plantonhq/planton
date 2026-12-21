package protobufyaml

// Kubernetes' own YAML loads as written. Two spellings a platform engineer
// copies straight out of a Kubernetes manifest do not match the proto shape
// Planton stores them in, and protojson alone refuses both:
//
//   - IntOrString. Kubernetes writes a port or a rollout budget as a number
//     (`port: 8080`, `maxUnavailable: 1`) or as a name (`port: http`). Planton
//     keeps such a field as a proto `string` marked
//     `(dev.planton.shared.options.kubernetes_int_or_string)`, and protojson
//     refuses a JSON number in a string field. A whole number on a marked
//     field is rewritten to its decimal text, so `8080` loads as "8080". A
//     fraction (1.5) is no IntOrString and stays protojson's to refuse.
//   - The reference wrapper. A field that may point at another resource is a
//     `dev.planton.shared.foreignkey.v1.StringValueOrRef`: `{value: ...}` or
//     `{valueFrom: ...}`. Kubernetes writes the same field as a bare name
//     (`storageClassName: fast-ssd`), so a bare string there is rewritten to
//     `{value: "fast-ssd"}`.
//
// The rewrite runs on the JSON between YAML-to-JSON and protojson, walking it
// against the target message's descriptor, so every loader that hands YAML to
// protojson shares it and none re-spells a manifest by hand. It touches only
// the two shapes above: unknown keys, every other value and the
// google.protobuf.* well-known types pass through for protojson to judge.

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/iac/specprojection"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const stringValueOrRefFullName protoreflect.FullName = "dev.planton.shared.foreignkey.v1.StringValueOrRef"

// NormalizeKubernetesSpelling rewrites the Kubernetes spellings in a JSON
// document bound for the message md into the shapes protojson loads. The
// input bytes come back untouched when nothing needed rewriting.
func NormalizeKubernetesSpelling(jsonBytes []byte, md protoreflect.MessageDescriptor) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(jsonBytes))
	// Numbers stay their exact text, so an int64 above 2^53 keeps every digit
	// through the re-encode below.
	decoder.UseNumber()
	var document any
	if err := decoder.Decode(&document); err != nil {
		return nil, errors.Wrap(err, "decoding manifest json for kubernetes spelling")
	}
	if !normalizeMessage(document, md) {
		return jsonBytes, nil
	}
	normalized, err := json.Marshal(document)
	if err != nil {
		return nil, errors.Wrap(err, "encoding manifest json after kubernetes spelling")
	}
	return normalized, nil
}

// normalizeMessage rewrites the fields of one JSON object in place and
// reports whether anything changed.
func normalizeMessage(value any, md protoreflect.MessageDescriptor) bool {
	object, ok := value.(map[string]any)
	if !ok || isWellKnownType(md) {
		return false
	}
	changed := false
	for key, fieldValue := range object {
		fd := fieldByJSONOrProtoName(md, key)
		if fd == nil {
			continue
		}
		if rewritten, fieldChanged := normalizeField(fieldValue, fd); fieldChanged {
			object[key] = rewritten
			changed = true
		}
	}
	return changed
}

// normalizeField applies the element rewrite to a singular value, to every
// list element, or to every map value, as the field's cardinality says.
func normalizeField(value any, fd protoreflect.FieldDescriptor) (any, bool) {
	switch {
	case fd.IsMap():
		entries, ok := value.(map[string]any)
		if !ok {
			return value, false
		}
		changed := false
		for key, entry := range entries {
			if rewritten, entryChanged := normalizeElement(entry, fd.MapValue()); entryChanged {
				entries[key] = rewritten
				changed = true
			}
		}
		return entries, changed
	case fd.IsList():
		items, ok := value.([]any)
		if !ok {
			return value, false
		}
		changed := false
		for i, item := range items {
			if rewritten, itemChanged := normalizeElement(item, fd); itemChanged {
				items[i] = rewritten
				changed = true
			}
		}
		return items, changed
	default:
		return normalizeElement(value, fd)
	}
}

// normalizeElement rewrites one value of the field's element type: a bare
// string for the reference wrapper, a whole number for a marked IntOrString,
// and recurses into every other message.
func normalizeElement(value any, fd protoreflect.FieldDescriptor) (any, bool) {
	if md := fd.Message(); md != nil {
		if text, isString := value.(string); isString && md.FullName() == stringValueOrRefFullName {
			return map[string]any{"value": text}, true
		}
		return value, normalizeMessage(value, md)
	}
	if fd.Kind() != protoreflect.StringKind || !specprojection.IsKubernetesIntOrStringField(fd) {
		return value, false
	}
	if number, isNumber := value.(json.Number); isNumber && isWholeNumber(number) {
		return number.String(), true
	}
	return value, false
}

// isWholeNumber reports whether a JSON number is written as an integer: JSON's
// number grammar makes anything without a fraction or an exponent one.
func isWholeNumber(number json.Number) bool {
	return !strings.ContainsAny(number.String(), ".eE")
}

// isWellKnownType reports whether md is one of protobuf's own types (Struct,
// Value, the wrappers, Timestamp, Duration, Any), whose JSON forms protojson
// owns and whose contents are never a manifest's fields.
func isWellKnownType(md protoreflect.MessageDescriptor) bool {
	return strings.HasPrefix(string(md.FullName()), "google.protobuf.")
}

// fieldByJSONOrProtoName finds the field a JSON key names. protojson accepts
// both the camelCase JSON name and the proto name, so the rewrite does too.
func fieldByJSONOrProtoName(md protoreflect.MessageDescriptor, key string) protoreflect.FieldDescriptor {
	if fd := md.Fields().ByJSONName(key); fd != nil {
		return fd
	}
	return md.Fields().ByName(protoreflect.Name(key))
}
