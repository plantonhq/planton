package specprojection

import (
	"fmt"
	"strconv"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// flattenOpts tunes how Flatten emits keys.
//
// preserveJSONNames keeps the protojson camelCase keys instead of renaming proto
// fields to snake_case. The snake_case path matches the snake_case variables.tf
// that provider-abstraction modules consume; the camelCase path is used for the
// manifest-projection tfvars, whose `spec` subtree is fed verbatim to a
// kubernetes_manifest resource (whose JSON keys are the CRD's camelCase keys).
// Either way, type rules act on message *type*, not key case, so flattening
// (StringValueOrRef -> string) and skipping (ValueFromRef) behave
// identically under both.
//
// int64AsNumber writes every 64-bit integer field as a JSON number. Protojson
// writes those fields as strings ("1000"), which a typed Terraform variable
// converts back but a Kubernetes API server refuses for an integer property,
// so the manifest-projection path -- the one that becomes a cluster object --
// turns them into numbers here.
type flattenOpts struct {
	preserveJSONNames bool
	int64AsNumber     bool
}

// within returns the options for walking into a field of message md. Inside
// one of Kubernetes' own types (IsKubernetesAPIMessage), every kind writes
// Kubernetes' spelling: its JSON keys and 64-bit integers as numbers. The
// field's own key belongs to its parent and keeps the parent's style.
func (o flattenOpts) within(md protoreflect.MessageDescriptor) flattenOpts {
	if IsKubernetesAPIMessage(md) {
		return flattenOpts{preserveJSONNames: true, int64AsNumber: true}
	}
	return o
}

// Flatten walks a JSON map (produced by protojson.Marshal + json.Unmarshal)
// alongside a proto message descriptor, applying type rules to transform the
// map in-place. Wrapper types are flattened to primitives, skipped fields are
// removed, and proto field keys are renamed from JSON camelCase to snake_case.
//
// Key renaming is done here (not in the HCL writer) because only the flatten
// step has the proto descriptor to distinguish proto field names (which need
// snake_case conversion) from user-defined map keys like environment variable
// names (which must be preserved verbatim).
//
// The function handles all three shapes in which a flattened type can appear:
//
//   - Singular message field: {"namespace": {"value": "ns"}} -> {"namespace": "ns"}
//   - Map with message values: {"variables": {"K": {"value": "v"}}} -> {"variables": {"K": "v"}}
//   - Repeated message field: [{"value": "a"}, {"value": "b"}] -> ["a", "b"]
//
// Three field markers reshape a value for a Kubernetes custom resource whose
// upstream key has no direct proto form: a `kubernetes_int_or_string` string
// writes an all-digit value as a number ("8080" -> 8080), a
// `kubernetes_list_valued_map` map writes each wrapper value as its bare list
// ({"k": {"values": ["a"]}} -> {"k": ["a"]}), and a
// `kubernetes_map_valued_map` map writes each wrapper value as its bare map
// ({"k": {"entries": {"a": x}}} -> {"k": {"a": x}}).
//
// After processing each field, if the value remains a nested map (not flattened
// and not skipped), the function recurses into it with the corresponding nested
// message descriptor.
func Flatten(data map[string]interface{}, md protoreflect.MessageDescriptor, rules map[string]TypeRule) {
	flattenWithOpts(data, md, rules, flattenOpts{})
}

func flattenWithOpts(data map[string]interface{}, md protoreflect.MessageDescriptor, rules map[string]TypeRule, opts flattenOpts) {
	fields := md.Fields()

	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		jsonKey := jsonFieldName(fd)

		val, exists := data[jsonKey]
		if !exists {
			continue
		}

		// A manifest-only word is dropped before anything else looks at it:
		// this check runs ahead of the message-kind branch because the fields
		// it serves are scalars (the type rules below apply to messages only),
		// and ahead of the key rename so the drop is by the JSON key protojson
		// wrote. Both the snake_case path and the manifest projection take it.
		if IsManifestOnlyField(fd) {
			delete(data, jsonKey)
			continue
		}

		// Choose the emitted key. Default: rename JSON camelCase -> snake_case
		// (the proto field name is already snake_case by convention). Manifest
		// projection: keep the camelCase JSON key, which is the CRD's own key.
		activeKey := jsonKey
		if !opts.preserveJSONNames {
			snakeKey := string(fd.Name())
			if snakeKey != jsonKey {
				delete(data, jsonKey)
				data[snakeKey] = val
			}
			activeKey = snakeKey
		}

		if IsKubernetesIntOrStringField(fd) {
			data[activeKey] = intOrString(val)
			continue
		}

		if opts.int64AsNumber {
			if numbered, ok := int64FieldAsNumbers(fd, val); ok {
				data[activeKey] = numbered
				continue
			}
		}

		if fd.Kind() != protoreflect.MessageKind {
			continue
		}

		if fd.IsMap() {
			flattenMapField(data, activeKey, fd, val, rules, opts)
			continue
		}

		if fd.IsList() {
			flattenListField(data, activeKey, fd, val, rules, opts)
			continue
		}

		flattenSingularField(data, activeKey, fd, val, rules, opts)
	}
}

// flattenSingularField handles a non-repeated, non-map message field.
func flattenSingularField(data map[string]interface{}, jsonKey string, fd protoreflect.FieldDescriptor, val interface{}, rules map[string]TypeRule, opts flattenOpts) {
	msgName := string(fd.Message().FullName())
	rule, hasRule := rules[msgName]

	if hasRule && rule.Skip {
		delete(data, jsonKey)
		return
	}

	if hasRule && rule.FlattenTo != "" && rule.ExtractValue != nil {
		extracted, err := rule.ExtractValue(val)
		if err != nil {
			// On extraction error, remove the field rather than emitting
			// malformed output. The error likely means valueFrom was present,
			// which is an orchestrator concept that should have been resolved.
			delete(data, jsonKey)
			return
		}
		data[jsonKey] = extracted
		return
	}

	// No rule -- recurse into the nested map if possible.
	if nested, ok := val.(map[string]interface{}); ok {
		flattenWithOpts(nested, fd.Message(), rules, opts.within(fd.Message()))
	}
}

// flattenMapField handles a proto map<K, V> field. In JSON, proto maps are
// objects: {"key1": value1, "key2": value2}. When the map's value type has a
// flatten rule, each value in the map is flattened individually.
func flattenMapField(data map[string]interface{}, jsonKey string, fd protoreflect.FieldDescriptor, val interface{}, rules map[string]TypeRule, opts flattenOpts) {
	mapObj, ok := val.(map[string]interface{})
	if !ok {
		return
	}

	valueDesc := fd.MapValue()
	if valueDesc.Kind() != protoreflect.MessageKind {
		return
	}

	if IsKubernetesListValuedMapField(fd) {
		unwrapListValues(mapObj, valueDesc.Message(), rules, opts)
		return
	}

	if IsKubernetesMapValuedMapField(fd) {
		unwrapMapValues(mapObj, valueDesc.Message(), rules, opts)
		return
	}

	valueMsgName := string(valueDesc.Message().FullName())
	rule, hasRule := rules[valueMsgName]

	if hasRule && rule.Skip {
		delete(data, jsonKey)
		return
	}

	if hasRule && rule.FlattenTo != "" && rule.ExtractValue != nil {
		for k, v := range mapObj {
			extracted, err := rule.ExtractValue(v)
			if err != nil {
				delete(mapObj, k)
				continue
			}
			mapObj[k] = extracted
		}
		return
	}

	// No flatten rule on the value type -- recurse into each value.
	for _, v := range mapObj {
		if nested, ok := v.(map[string]interface{}); ok {
			flattenWithOpts(nested, valueDesc.Message(), rules, opts.within(valueDesc.Message()))
		}
	}
}

// flattenListField handles a repeated message field. In JSON, these are arrays.
// When the element type has a flatten rule, each element is flattened.
func flattenListField(data map[string]interface{}, jsonKey string, fd protoreflect.FieldDescriptor, val interface{}, rules map[string]TypeRule, opts flattenOpts) {
	arr, ok := val.([]interface{})
	if !ok {
		return
	}

	elemMsgName := string(fd.Message().FullName())
	rule, hasRule := rules[elemMsgName]

	if hasRule && rule.Skip {
		delete(data, jsonKey)
		return
	}

	if hasRule && rule.FlattenTo != "" && rule.ExtractValue != nil {
		for i, elem := range arr {
			extracted, err := rule.ExtractValue(elem)
			if err != nil {
				arr[i] = nil
				continue
			}
			arr[i] = extracted
		}
		return
	}

	// No flatten rule -- recurse into each element.
	for _, elem := range arr {
		if nested, ok := elem.(map[string]interface{}); ok {
			flattenWithOpts(nested, fd.Message(), rules, opts.within(fd.Message()))
		}
	}
}

// intOrString writes a Kubernetes IntOrString the way the API server reads
// one: an all-digit string becomes a number (a JSON number, as protojson
// writes every other integer the projection carries), anything else stays a
// string. A Kubernetes port name always contains a letter, so the split never
// turns a name into a number.
func intOrString(val interface{}) interface{} {
	s, ok := val.(string)
	if !ok || s == "" {
		return val
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return val
		}
	}
	// 53 bits: every integer up to this bound is exact as a JSON number.
	n, err := strconv.ParseUint(s, 10, 53)
	if err != nil {
		return val
	}
	return float64(n)
}

// int64FieldAsNumbers rewrites a 64-bit integer field's protojson strings as
// JSON numbers: the singular value, every element of a repeated field, or every
// value of a map. It reports false for any other field, leaving it to the rest
// of the walk.
func int64FieldAsNumbers(fd protoreflect.FieldDescriptor, val interface{}) (interface{}, bool) {
	kind := fd.Kind()
	if fd.IsMap() {
		kind = fd.MapValue().Kind()
	}
	if !is64BitIntegerKind(kind) {
		return nil, false
	}
	switch typed := val.(type) {
	case []interface{}:
		for i, elem := range typed {
			typed[i] = int64Number(elem)
		}
		return typed, true
	case map[string]interface{}:
		for k, elem := range typed {
			typed[k] = int64Number(elem)
		}
		return typed, true
	default:
		return int64Number(val), true
	}
}

func is64BitIntegerKind(kind protoreflect.Kind) bool {
	switch kind {
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return true
	}
	return false
}

// int64Number turns one protojson 64-bit integer string into a number. A value
// beyond 53 bits stays a string: a JSON number that large is not exact in the
// float64 every consumer of this map decodes it into, and a silently rounded
// integer is worse than the API server refusing it in plain words.
func int64Number(val interface{}) interface{} {
	s, ok := val.(string)
	if !ok {
		return val
	}
	const exact = 1 << 53
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		if n > exact || n < -exact {
			return val
		}
		return float64(n)
	}
	if n, err := strconv.ParseUint(s, 10, 64); err == nil && n <= exact {
		return float64(n)
	}
	return val
}

// unwrapListValues replaces each value of a list-valued map -- a wrapper
// message around one repeated field -- with that field's bare list, the
// custom resource's own shape, and projects the list's elements by their own
// type's rules. An entry whose wrapper holds no elements becomes an empty
// list, because protojson omits the empty repeated field inside it.
func unwrapListValues(mapObj map[string]interface{}, wrapper protoreflect.MessageDescriptor, rules map[string]TypeRule, opts flattenOpts) {
	listField := wrapper.Fields().Get(0)
	listKey := jsonFieldName(listField)
	for k, v := range mapObj {
		items := []interface{}{}
		if w, ok := v.(map[string]interface{}); ok {
			if arr, ok := w[listKey].([]interface{}); ok {
				items = arr
			}
		}
		if listField.Kind() == protoreflect.MessageKind {
			holder := map[string]interface{}{listKey: items}
			flattenListField(holder, listKey, listField, items, rules, opts)
			mapObj[k] = holder[listKey]
			continue
		}
		mapObj[k] = items
	}
}

// unwrapMapValues writes each value of a `kubernetes_map_valued_map` map as
// the bare inner map its wrapper holds ({"k": {"entries": {"a": x}}} ->
// {"k": {"a": x}}), projecting the inner values by their own type's rules.
// The wrapper's single field is the inner map (the marker test pins that
// shape); a wrapper the author left empty becomes an empty map, the object's
// own form of "no entries".
func unwrapMapValues(mapObj map[string]interface{}, wrapper protoreflect.MessageDescriptor, rules map[string]TypeRule, opts flattenOpts) {
	mapField := wrapper.Fields().Get(0)
	mapKey := jsonFieldName(mapField)
	for k, v := range mapObj {
		inner := map[string]interface{}{}
		if w, ok := v.(map[string]interface{}); ok {
			if m, ok := w[mapKey].(map[string]interface{}); ok {
				inner = m
			}
		}
		holder := map[string]interface{}{mapKey: inner}
		flattenMapField(holder, mapKey, mapField, inner, rules, opts)
		mapObj[k] = holder[mapKey]
	}
}

// jsonFieldName returns the JSON field name that protojson uses for a proto
// field. protojson uses lowerCamelCase (the JSON name from the proto
// descriptor), not the proto field name.
func jsonFieldName(fd protoreflect.FieldDescriptor) string {
	// protojson uses the field's JSONName(), which is the lowerCamelCase
	// form of the proto field name (or an explicit json_name option).
	name := fd.JSONName()
	if name == "" {
		return string(fd.Name())
	}
	return name
}

// lookupRule returns the TypeRule for a message field's type, if one exists.
// Exported for use by the variablestf generator.
func lookupRule(fd protoreflect.FieldDescriptor, rules map[string]TypeRule) (TypeRule, bool) {
	if fd.Kind() != protoreflect.MessageKind {
		return TypeRule{}, false
	}

	var msgDesc protoreflect.MessageDescriptor
	if fd.IsMap() {
		valDesc := fd.MapValue()
		if valDesc.Kind() != protoreflect.MessageKind {
			return TypeRule{}, false
		}
		msgDesc = valDesc.Message()
	} else {
		msgDesc = fd.Message()
	}

	fullName := string(msgDesc.FullName())
	rule, ok := rules[fullName]
	return rule, ok
}

// fieldMessageFullName returns the full proto name of the message type for a
// field, handling map fields by looking at the map value descriptor. Returns
// empty string for non-message fields.
func fieldMessageFullName(fd protoreflect.FieldDescriptor) string {
	if fd.Kind() != protoreflect.MessageKind {
		return ""
	}
	if fd.IsMap() {
		valDesc := fd.MapValue()
		if valDesc.Kind() != protoreflect.MessageKind {
			return ""
		}
		return string(valDesc.Message().FullName())
	}
	return string(fd.Message().FullName())
}

// resolveMessageRule checks the rules map for a given proto full name and
// returns the rule if found. This is a convenience for callers that already
// have the full name string.
func resolveMessageRule(fullName string, rules map[string]TypeRule) (TypeRule, bool) {
	if fullName == "" {
		return TypeRule{}, false
	}
	rule, ok := rules[fullName]
	return rule, ok
}

// init-time validation: ensure DefaultRules ExtractValue functions are non-nil
// where FlattenTo is set. Catches programming errors at import time.
func init() {
	for name, rule := range DefaultRules() {
		if rule.FlattenTo != "" && rule.ExtractValue == nil {
			panic(fmt.Sprintf("specprojection: rule %q has FlattenTo=%q but nil ExtractValue", name, rule.FlattenTo))
		}
	}
}
