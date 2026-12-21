//go:build !codegen
// +build !codegen

// Upstream definitions: the Kubernetes lane's provider side. Where the
// Terraform lane reads a provider's distilled `providers schema -json` into
// Block, this reads the upstream definitions a Kubernetes kind installs (a
// CustomResourceDefinition, a chart's values.yaml or values.schema.json, as
// pkg/kubernetes/upstreamschemas stores them) into the SAME Block model in
// memory, so ConfigurableArgs -- the leaf walk, its dotted paths, its "no
// index, no key" rule -- is shared by both lanes and nothing is written back.
//
// The mapping, for an OpenAPI v3 / JSON schema node (a CRD's openAPIV3Schema,
// a values.schema.json):
//
//   - an object with properties is walked: each property is a child. A child
//     object with properties is a NestedBlock (nesting "single"); a child
//     array whose items are such an object is a NestedBlock (nesting
//     "list"); a child object with no properties whose additionalProperties
//     is such an object is a NestedBlock (nesting "map", its properties
//     walked, no key in the path). Lists and maps nest through each other
//     to any depth (a map of lists of objects) down to that object. x-kubernetes-preserve-unknown-fields does
//     not stop the walk when properties are declared.
//   - everything else is ONE leaf Attribute: a scalar, an array of scalars,
//     x-kubernetes-int-or-string, an object with no properties (with or
//     without preserve-unknown-fields, with a scalar or boolean
//     additionalProperties). A leaf is Optional, and Required too when its
//     parent's `required` names it. Its Type is the upstream type as a JSON
//     string ("string", "integer", "number", "boolean", "array", "object",
//     "int-or-string"; absent when upstream declares none), which
//     Attribute.Children reads as a scalar, so the leaf stays a leaf.
//   - a CRD contributes only its storage version's spec: metadata and status
//     are never configuration. Required-ness of a nested block is not
//     modeled (Block has no such field); CRDs carry no deprecation.
//
// A values.yaml with no schema is walked by its own shape: a map with keys
// is walked (a nested map is a NestedBlock "single"); a scalar, null, {} or
// [] is one leaf; a list of maps is a NestedBlock "list" over the union of
// its elements' keys; a list of scalars is one leaf. Keys keep the spelling
// upstream wrote (YAML 1.2, so `on:` stays "on"); comments are ignored.
//
// Paths are upstream's JSON names as written (camelCase), e.g.
// "groups.rules.alert". The spec census's proto names meet them through the
// kind's iac/provider-parity.yaml, not through any renaming here.

package providerparity

import (
	"encoding/json"
	"strings"

	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
)

// CRDBlock reads a CustomResourceDefinition body and returns the Block of its
// storage version's spec (openAPIV3Schema.properties.spec) and that version's
// name. The storage version is the one the API server persists, so it is the
// shape a kind's manifests must ultimately fit.
func CRDBlock(body []byte) (*Block, string, error) {
	return crdBlock(body, "")
}

// CRDVersionBlock is CRDBlock for one served version: the version a
// projection kind applies (its registry api_version), which is the schema
// its manifests are validated against -- and the one the mirror test in
// pkg/kubernetes/manifestprojection compares types with, so the two checks
// read one schema.
func CRDVersionBlock(body []byte, version string) (*Block, error) {
	block, _, err := crdBlock(body, version)
	return block, err
}

// crdBlock reads the spec Block of the named served version, or of the
// storage version when version is empty.
func crdBlock(body []byte, version string) (*Block, string, error) {
	var crd struct {
		Kind string `yaml:"kind"`
		Spec struct {
			Versions []struct {
				Name    string `yaml:"name"`
				Served  bool   `yaml:"served"`
				Storage bool   `yaml:"storage"`
				Schema  struct {
					OpenAPIV3Schema *jsonSchema `yaml:"openAPIV3Schema"`
				} `yaml:"schema"`
			} `yaml:"versions"`
		} `yaml:"spec"`
	}
	if err := yaml.Unmarshal(body, &crd); err != nil {
		return nil, "", errors.Wrap(err, "reading the CustomResourceDefinition")
	}
	if crd.Kind != "CustomResourceDefinition" {
		return nil, "", errors.Errorf("document is kind %q, not CustomResourceDefinition", crd.Kind)
	}
	which := "storage version"
	if version != "" {
		which = "served version"
	}
	for _, v := range crd.Spec.Versions {
		if !v.Served || (version == "" && !v.Storage) || (version != "" && v.Name != version) {
			continue
		}
		root := v.Schema.OpenAPIV3Schema
		if root == nil {
			return nil, "", errors.Errorf("%s %s carries no openAPIV3Schema", which, v.Name)
		}
		spec, ok := root.Properties["spec"]
		if !ok || spec == nil {
			return nil, "", errors.Errorf("%s %s's schema declares no spec", which, v.Name)
		}
		w := &schemaWalker{root: root}
		block := w.objectBlock(spec)
		if block == nil {
			// A spec with no declared properties (preserve-unknown-fields
			// alone) has no leaves to account; it is an empty surface, not
			// an error.
			block = &Block{}
		}
		return block, v.Name, nil
	}
	if version != "" {
		return nil, "", errors.Errorf("the definition serves no version %s", version)
	}
	return nil, "", errors.New("no served version is marked storage: true")
}

// ValuesBlock reads a chart's values into a Block. When schema (the chart's
// values.schema.json body; JSON or YAML) is non-empty, it is walked from its
// root with the CustomResourceDefinition rules; otherwise values (the chart's
// values.yaml) is walked by its own shape.
func ValuesBlock(values []byte, schema []byte) (*Block, error) {
	if len(strings.TrimSpace(string(schema))) > 0 {
		var root jsonSchema
		if err := yaml.Unmarshal(schema, &root); err != nil {
			return nil, errors.Wrap(err, "reading the values schema")
		}
		w := &schemaWalker{root: &root}
		block := w.objectBlock(&root)
		if block == nil {
			block = &Block{}
		}
		return block, nil
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(values, &doc); err != nil {
		return nil, errors.Wrap(err, "reading the chart values")
	}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return &Block{}, nil // an empty values.yaml configures nothing
	}
	root := resolveAlias(doc.Content[0])
	if root.Kind == yaml.ScalarNode && root.Tag == "!!null" {
		return &Block{}, nil
	}
	if root.Kind != yaml.MappingNode {
		return nil, errors.Errorf("chart values are a %s, not a map of keys", nodeKindName(root))
	}
	block := &Block{}
	addValuesMapping(block, root)
	return block, nil
}

// jsonSchema is the subset of an OpenAPI v3 / JSON schema node the walk
// reads. Type and AdditionalProperties vary in shape (a string or a list; a
// boolean or a schema), so they are kept as nodes and read on demand.
type jsonSchema struct {
	Type                 yaml.Node              `yaml:"type"`
	Properties           map[string]*jsonSchema `yaml:"properties"`
	Required             []string               `yaml:"required"`
	Items                yaml.Node              `yaml:"items"`
	AdditionalProperties yaml.Node              `yaml:"additionalProperties"`
	AllOf                []*jsonSchema          `yaml:"allOf"`
	Ref                  string                 `yaml:"$ref"`
	Definitions          map[string]*jsonSchema `yaml:"definitions"`
	Defs                 map[string]*jsonSchema `yaml:"$defs"`
	// Components holds an OpenAPI v3 document's named schemas (Kubernetes'
	// own published API), which its $refs name as #/components/schemas/x.
	Components struct {
		Schemas map[string]*jsonSchema `yaml:"schemas"`
	} `yaml:"components"`
	IntOrString     bool `yaml:"x-kubernetes-int-or-string"`
	PreserveUnknown bool `yaml:"x-kubernetes-preserve-unknown-fields"`
	// Format is the OpenAPI format; Kubernetes' own published API spells an
	// IntOrString "int-or-string" here, where a CRD sets
	// x-kubernetes-int-or-string.
	Format string `yaml:"format"`
	// Pattern is the string pattern a value must match. A CRD writes a
	// Kubernetes Quantity as an int-or-string carrying the Quantity grammar
	// here, which is how the walk tells the two apart.
	Pattern string `yaml:"pattern"`
}

// isIntOrString reports whether s is a Kubernetes IntOrString, in either
// spelling upstream writes it.
func isIntOrString(s *jsonSchema) bool {
	return s != nil && (s.IntOrString || s.Format == "int-or-string")
}

// schemaWalker walks one schema document; root resolves local $refs
// ("#/definitions/x", "#/$defs/x" in values schemas, "#/components/schemas/x"
// in Kubernetes' own OpenAPI), which CRDs never use. resolving guards a recursive reference: a schema that refers back to
// itself is a leaf at the point it recurs.
type schemaWalker struct {
	root      *jsonSchema
	resolving map[string]bool
}

// resolve follows s's local $ref, if any, returning the referenced schema and
// a release func; a reference that cannot be followed (remote, missing, or
// recursive) resolves to nil.
func (w *schemaWalker) resolve(s *jsonSchema) (*jsonSchema, func()) {
	noop := func() {}
	if s == nil || s.Ref == "" {
		return s, noop
	}
	ref := s.Ref
	if w.resolving[ref] {
		return nil, noop
	}
	var target *jsonSchema
	switch {
	case strings.HasPrefix(ref, "#/definitions/"):
		target = w.root.Definitions[strings.TrimPrefix(ref, "#/definitions/")]
	case strings.HasPrefix(ref, "#/$defs/"):
		target = w.root.Defs[strings.TrimPrefix(ref, "#/$defs/")]
	case strings.HasPrefix(ref, componentRefPrefix):
		target = w.root.Components.Schemas[strings.TrimPrefix(ref, componentRefPrefix)]
	}
	if target == nil {
		return nil, noop
	}
	if w.resolving == nil {
		w.resolving = map[string]bool{}
	}
	w.resolving[ref] = true
	inner, release := w.resolve(target)
	return inner, func() {
		release()
		delete(w.resolving, ref)
	}
}

// schemaType is s's declared type: the first non-"null" entry when upstream
// gives a list (["object","null"]); inferred as object or array from
// properties, allOf, additionalProperties or items when upstream declares
// none.
func schemaType(s *jsonSchema) string {
	switch s.Type.Kind {
	case yaml.ScalarNode:
		return s.Type.Value
	case yaml.SequenceNode:
		for _, t := range s.Type.Content {
			if t.Value != "null" {
				return t.Value
			}
		}
	}
	if len(s.Properties) > 0 || len(s.AllOf) > 0 || s.AdditionalProperties.Kind == yaml.MappingNode {
		return "object"
	}
	if s.Items.Kind != 0 {
		return "array"
	}
	return ""
}

// properties is s's own properties merged with those of its allOf members
// (a values schema's way of composing an object), with the required lists
// merged alike.
func (w *schemaWalker) properties(s *jsonSchema) (map[string]*jsonSchema, map[string]bool) {
	props := map[string]*jsonSchema{}
	required := map[string]bool{}
	for name, p := range s.Properties {
		props[name] = p
	}
	for _, r := range s.Required {
		required[r] = true
	}
	for _, member := range s.AllOf {
		m, release := w.resolve(member)
		if m != nil {
			mp, mr := w.properties(m)
			for name, p := range mp {
				if _, ok := props[name]; !ok {
					props[name] = p
				}
			}
			for r := range mr {
				required[r] = true
			}
		}
		release()
	}
	return props, required
}

// subSchema decodes a node that holds a schema (items, additionalProperties);
// nil when it holds none (absent, a boolean, or a tuple list of items).
func subSchema(n yaml.Node) *jsonSchema {
	if n.Kind != yaml.MappingNode {
		return nil
	}
	var s jsonSchema
	if n.Decode(&s) != nil {
		return nil
	}
	return &s
}

// objectBlock returns the Block an object schema with properties walks to,
// or nil when s is not such an object (it is then a leaf to its parent).
func (w *schemaWalker) objectBlock(s *jsonSchema) *Block {
	s, release := w.resolve(s)
	defer release()
	if s == nil || isIntOrString(s) || schemaType(s) != "object" {
		return nil
	}
	props, required := w.properties(s)
	if len(props) == 0 {
		return nil
	}
	block := &Block{}
	for name, p := range props {
		w.addChild(block, name, p, required[name])
	}
	return block
}

// nested returns the NestedBlock s walks to as a child -- an object with
// properties ("single"), an array of them ("list"), or a map of them ("map")
// -- or nil when s is a leaf.
func (w *schemaWalker) nested(s *jsonSchema) *NestedBlock {
	s, release := w.resolve(s)
	defer release()
	if s == nil || isIntOrString(s) {
		return nil
	}
	switch schemaType(s) {
	case "object":
		if b := w.objectBlock(s); b != nil {
			return &NestedBlock{NestingMode: "single", Block: b}
		}
		// A map's value and a list's item may themselves be a map or a
		// list (a map of lists of secret selectors, a map of maps of
		// files): every level is walked through, with no key or index in
		// the path, down to the object whose properties are the settings.
		if value := subSchema(s.AdditionalProperties); value != nil {
			if inner := w.nested(value); inner != nil {
				return &NestedBlock{NestingMode: "map", Block: inner.Block}
			}
		}
	case "array":
		if item := subSchema(s.Items); item != nil {
			if inner := w.nested(item); inner != nil {
				return &NestedBlock{NestingMode: "list", Block: inner.Block}
			}
		}
	}
	return nil
}

func (w *schemaWalker) addChild(block *Block, name string, s *jsonSchema, required bool) {
	if nb := w.nested(s); nb != nil {
		if block.Blocks == nil {
			block.Blocks = map[string]*NestedBlock{}
		}
		block.Blocks[name] = nb
		return
	}
	typ := ""
	r, release := w.resolve(s)
	if r != nil {
		typ = schemaType(r)
		if isIntOrString(r) {
			typ = intOrStringType
			if r.Pattern != "" {
				// A Quantity ("1Gi", or a plain number), spelled as an
				// int-or-string with the Quantity grammar.
				typ = quantityType
			}
		}
	}
	release()
	addLeaf(block, name, typ, required)
}

// intOrStringType is the type the walk records on a Kubernetes IntOrString
// leaf.
const intOrStringType = "int-or-string"

// quantityType is the type the walk records on a Kubernetes Quantity a CRD
// spells as an int-or-string.
const quantityType = "quantity"

func addLeaf(block *Block, name, typ string, required bool) {
	if block.Attributes == nil {
		block.Attributes = map[string]*Attribute{}
	}
	a := &Attribute{Optional: true, Required: required}
	if typ != "" {
		a.Type, _ = json.Marshal(typ)
	}
	block.Attributes[name] = a
}

// addValuesMapping walks one values.yaml map into block. A YAML merge key
// (`<<: *defaults`) contributes the merged map's keys, as Helm reads it; a
// key written explicitly wins over a merged one.
func addValuesMapping(block *Block, m *yaml.Node) {
	var merges []*yaml.Node
	for i := 0; i+1 < len(m.Content); i += 2 {
		key, value := m.Content[i], resolveAlias(m.Content[i+1])
		if key.Tag == "!!merge" {
			merges = append(merges, value)
			continue
		}
		addValuesChild(block, key.Value, value)
	}
	for _, merged := range merges {
		sources := []*yaml.Node{merged}
		if merged.Kind == yaml.SequenceNode {
			sources = merged.Content
		}
		for _, src := range sources {
			src = resolveAlias(src)
			if src.Kind != yaml.MappingNode {
				continue
			}
			extra := &Block{}
			addValuesMapping(extra, src)
			mergeBlockInto(block, extra, false)
		}
	}
}

func addValuesChild(block *Block, name string, value *yaml.Node) {
	if nb := valuesNested(value); nb != nil {
		if block.Blocks == nil {
			block.Blocks = map[string]*NestedBlock{}
		}
		block.Blocks[name] = nb
		return
	}
	addLeaf(block, name, valuesLeafType(value), false)
}

// valuesNested returns the NestedBlock a values node walks to (a map with
// keys, or a list with at least one such map), or nil for a leaf.
func valuesNested(n *yaml.Node) *NestedBlock {
	switch n.Kind {
	case yaml.MappingNode:
		if len(n.Content) == 0 {
			return nil
		}
		b := &Block{}
		addValuesMapping(b, n)
		if len(b.Attributes) == 0 && len(b.Blocks) == 0 {
			return nil
		}
		return &NestedBlock{NestingMode: "single", Block: b}
	case yaml.SequenceNode:
		union := &Block{}
		for _, el := range n.Content {
			el = resolveAlias(el)
			if el.Kind != yaml.MappingNode {
				continue
			}
			b := &Block{}
			addValuesMapping(b, el)
			mergeBlockInto(union, b, true)
		}
		if len(union.Attributes) == 0 && len(union.Blocks) == 0 {
			return nil
		}
		return &NestedBlock{NestingMode: "list", Block: union}
	}
	return nil
}

// mergeBlockInto adds src's children to dst. Two nested blocks of one name
// merge. Where one side has a leaf and the other a nested block, blockWins
// decides: across a list's elements the nested block wins (the elements that
// spell the child out say more than those that leave it a scalar); for a
// YAML merge key the key written explicitly in dst wins. A leaf already in
// dst is kept, taking src's type only when it had none.
func mergeBlockInto(dst, src *Block, blockWins bool) {
	for name, nb := range src.Blocks {
		if existing, ok := dst.Blocks[name]; ok {
			mergeBlockInto(existing.Block, nb.Block, blockWins)
			continue
		}
		if _, isLeaf := dst.Attributes[name]; isLeaf {
			if !blockWins {
				continue
			}
			delete(dst.Attributes, name)
		}
		if dst.Blocks == nil {
			dst.Blocks = map[string]*NestedBlock{}
		}
		dst.Blocks[name] = nb
	}
	for name, a := range src.Attributes {
		if _, isBlock := dst.Blocks[name]; isBlock {
			continue
		}
		if existing, ok := dst.Attributes[name]; ok {
			if len(existing.Type) == 0 {
				existing.Type = a.Type
			}
			continue
		}
		if dst.Attributes == nil {
			dst.Attributes = map[string]*Attribute{}
		}
		dst.Attributes[name] = a
	}
}

// valuesLeafType is a values.yaml leaf's type in the schema vocabulary;
// empty for null (upstream left the type unsaid).
func valuesLeafType(n *yaml.Node) string {
	switch n.Kind {
	case yaml.MappingNode:
		return "object"
	case yaml.SequenceNode:
		return "array"
	case yaml.ScalarNode:
		switch n.Tag {
		case "!!str":
			return "string"
		case "!!int":
			return "integer"
		case "!!float":
			return "number"
		case "!!bool":
			return "boolean"
		}
	}
	return ""
}

func resolveAlias(n *yaml.Node) *yaml.Node {
	for n != nil && n.Kind == yaml.AliasNode && n.Alias != nil {
		n = n.Alias
	}
	return n
}

func nodeKindName(n *yaml.Node) string {
	switch n.Kind {
	case yaml.SequenceNode:
		return "list"
	case yaml.ScalarNode:
		return "scalar"
	}
	return "document of unknown shape"
}
