//go:build !codegen
// +build !codegen

// Kubernetes' own types, read from the OpenAPI v3 document Kubernetes
// publishes for an API group version (stored in pkg/kubernetes/upstreamschemas
// as an "openapi" document). The catalog's shared types (shared_types.go) are
// measured against these schemas, once each.
//
// A named schema is walked with the same schemaWalker as a CRD or a values
// schema, so a leaf means the same thing in every lane: its $refs are
// followed (inline, or as the one member of an allOf, which is how Kubernetes
// documents a field of a named type), and Quantity and IntOrString, which
// declare no properties, are leaves.
//
// Beside the Block, the walk returns which named schema each position refers
// to. A shared type that holds another shared type (an Affinity holds a
// NodeAffinity) delegates that field to it only when upstream's field refers
// to the very schema the nested type is measured against: a type for type
// check, never a match by name.

package providerparity

import (
	"sort"

	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
)

// componentRefPrefix is how an OpenAPI v3 document refers to its named
// schemas.
const componentRefPrefix = "#/components/schemas/"

// OpenAPIDefinitions is one parsed OpenAPI v3 document's named schemas.
type OpenAPIDefinitions struct {
	root *jsonSchema
}

// ReadOpenAPI parses an OpenAPI v3 document (JSON or YAML). Kubernetes'
// core/v1 document is about 2 MB: parse it once per run and ask it for each
// type.
func ReadOpenAPI(body []byte) (*OpenAPIDefinitions, error) {
	var root jsonSchema
	if err := yaml.Unmarshal(body, &root); err != nil {
		return nil, errors.Wrap(err, "reading the OpenAPI document")
	}
	if len(root.Components.Schemas) == 0 {
		return nil, errors.New("the OpenAPI document declares no components.schemas")
	}
	return &OpenAPIDefinitions{root: &root}, nil
}

// merge adds other's named schemas that d does not hold. Kubernetes' group
// documents each carry the core/v1 types they reference, identical across
// documents, so the first copy stands.
func (d *OpenAPIDefinitions) merge(other *OpenAPIDefinitions) {
	for name, s := range other.root.Components.Schemas {
		if _, ok := d.root.Components.Schemas[name]; !ok {
			d.root.Components.Schemas[name] = s
		}
	}
}

// Has reports whether the document names a schema.
func (d *OpenAPIDefinitions) Has(name string) bool {
	return d.root.Components.Schemas[name] != nil
}

// Names returns every named schema, sorted.
func (d *OpenAPIDefinitions) Names() []string {
	names := make([]string, 0, len(d.root.Components.Schemas))
	for n := range d.root.Components.Schemas {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// TypeBlock returns the Block a named schema walks to, and refs: each
// position in it (a dotted path, no index or key, as ConfigurableArgs spells
// it) whose schema is another named schema, mapped to that name.
func (d *OpenAPIDefinitions) TypeBlock(name string) (*Block, map[string]string, error) {
	s := d.root.Components.Schemas[name]
	if s == nil {
		return nil, nil, errors.Errorf("the OpenAPI document names no schema %s", name)
	}
	w := &schemaWalker{root: d.root}
	block := w.objectBlock(s)
	if block == nil {
		block = &Block{}
	}
	refs := map[string]string{}
	d.collectRefs(w, "", s, refs, map[string]bool{name: true})
	return block, refs, nil
}

// collectRefs records, for each property under s, the named schema it
// refers to, and walks on into it.
func (d *OpenAPIDefinitions) collectRefs(w *schemaWalker, prefix string, s *jsonSchema, refs map[string]string, visiting map[string]bool) {
	props, _ := w.properties(s)
	for prop, child := range props {
		path := joinPath(prefix, prop)
		target, name := d.elementSchema(child)
		if target == nil {
			continue
		}
		if name != "" {
			refs[path] = name
			if visiting[name] {
				continue // a recursive type is a leaf where it recurs, as in the walk
			}
			visiting[name] = true
			d.collectRefs(w, path, target, refs, visiting)
			delete(visiting, name)
			continue
		}
		d.collectRefs(w, path, target, refs, visiting)
	}
}

// elementSchema follows a property to the object schema its settings live
// in: through an array's items and a map's values (no index or key in the
// path, as the walk), and through a $ref, inline or as an allOf's one
// member. name is the named schema reached, when one is.
func (d *OpenAPIDefinitions) elementSchema(s *jsonSchema) (*jsonSchema, string) {
	for depth := 0; s != nil && depth < 16; depth++ {
		switch {
		case s.Ref != "":
			name := refName(s.Ref)
			target := d.root.Components.Schemas[name]
			if target == nil {
				return nil, ""
			}
			return target, name
		case len(s.AllOf) == 1 && len(s.Properties) == 0:
			s = s.AllOf[0]
		case schemaType(s) == "array":
			s = subSchema(s.Items)
		case schemaType(s) == "object" && len(s.Properties) == 0:
			s = subSchema(s.AdditionalProperties)
		default:
			return s, ""
		}
	}
	return nil, ""
}

// refName is a component reference's schema name; empty for any other ref.
func refName(ref string) string {
	if len(ref) > len(componentRefPrefix) && ref[:len(componentRefPrefix)] == componentRefPrefix {
		return ref[len(componentRefPrefix):]
	}
	return ""
}
