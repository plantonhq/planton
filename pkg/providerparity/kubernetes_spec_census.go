//go:build !codegen
// +build !codegen

// The Kubernetes lane's spec census: the same descriptor walk as
// spec_census.go, recording each spec path twice -- in proto field names, the
// grammar every iac/provider-parity.yaml is written in, and in the JSON keys
// the kind's module writes upstream. An upstream definition (a CRD, a chart's
// values) names its settings by those JSON keys, so the Kubernetes lane
// matches on them exactly, the same zero-heuristic rule the Terraform lane
// applies to argument names; a recorded judgment is translated from proto to
// JSON before it is applied.
//
// Three projection markers change how a spec path is spelled upstream, read
// exactly as pkg/iac/specprojection writes them:
//
//   - kubernetes_list_valued_map and kubernetes_map_valued_map: the map's
//     value is a wrapper message around one repeated (or map) field, and the
//     projection writes the bare list (or map) in the wrapper's place, so the
//     wrapper's own field is no segment of the upstream path;
//   - kubernetes_int_or_string: one string field written as a number or a
//     name, one setting either way (a leaf, as any string is).
//
// A projection kind's envelope -- the spec fields that describe the object,
// not its spec (manifestprojection.EnvelopeOf: its name, namespace
// reference, labels and annotations) -- has no counterpart in the custom
// resource's spec by construction, exactly as a manifest_only field has none
// in any engine.
package providerparity

import (
	"sort"
	"strings"

	"github.com/plantonhq/planton/pkg/iac/specprojection"
	"github.com/plantonhq/planton/pkg/kubernetes/manifestprojection"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// KubernetesSpecCensus is one Kubernetes kind's spec surface in both
// spellings.
type KubernetesSpecCensus struct {
	// Leaves maps every spec leaf's proto path to its JSON path, both rooted
	// at "spec" (e.g. "spec.for_duration" -> "spec.for").
	Leaves map[string]string
	// Nodes maps every proto path the walk passed through, leaf or not, to
	// its JSON path, so a judgment that names a subtree translates too.
	Nodes map[string]string
	// WithoutCounterpart lists, in proto paths, the leaves that have no
	// upstream counterpart by construction: manifest_only fields and a
	// projection kind's envelope.
	WithoutCounterpart []string
	// Messages maps the proto path of every message-typed field (singular,
	// repeated, or a map's value) to its message, so the lane can tell a
	// field that holds one of the catalog's shared types (shared_types.go)
	// and account it by delegation.
	Messages map[string]protoreflect.MessageDescriptor
	// UnmarkedStrings holds, in JSON paths, every singular string leaf that
	// lacks the kubernetes_int_or_string marker, so the lane can tell a field
	// an upstream IntOrString reaches that would refuse a number.
	UnmarkedStrings map[string]bool
}

// ProtoPaths returns the census's leaves in proto paths, sorted.
func (c KubernetesSpecCensus) ProtoPaths() []string {
	out := make([]string, 0, len(c.Leaves))
	for p := range c.Leaves {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// JSONPath translates a proto path (a leaf or a subtree) to its JSON path.
// ok is false when the path names nothing in the spec.
func (c KubernetesSpecCensus) JSONPath(protoPath string) (string, bool) {
	j, ok := c.Nodes[protoPath]
	return j, ok
}

// CollectKubernetesSpecCensus walks one Kubernetes kind's spec descriptor.
// projection says whether the kind mirrors a custom resource (its registry
// entry carries kubernetes_manifest_projection), whose envelope is then
// read out of the comparison.
func CollectKubernetesSpecCensus(specMd protoreflect.MessageDescriptor, projection bool) KubernetesSpecCensus {
	c := KubernetesSpecCensus{Leaves: map[string]string{}, Nodes: map[string]string{specPathRoot: specPathRoot},
		Messages: map[string]protoreflect.MessageDescriptor{}, UnmarkedStrings: map[string]bool{}}
	var envelope manifestprojection.Envelope
	if projection {
		envelope = manifestprojection.EnvelopeOf(specMd)
	}
	w := kubernetesSpecWalk{census: &c, visited: map[protoreflect.FullName]bool{}}
	fields := specMd.Fields()
	w.visited[specMd.FullName()] = true
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		withoutCounterpart := projection && envelope.Holds(fd.JSONName())
		w.field(fd, specPathRoot, specPathRoot, withoutCounterpart)
	}
	sort.Strings(c.WithoutCounterpart)
	return c
}

type kubernetesSpecWalk struct {
	census  *KubernetesSpecCensus
	visited map[protoreflect.FullName]bool
}

func (w kubernetesSpecWalk) leaf(protoPath, jsonPath string, withoutCounterpart bool) {
	w.census.Leaves[protoPath] = jsonPath
	w.census.Nodes[protoPath] = jsonPath
	if withoutCounterpart {
		w.census.WithoutCounterpart = append(w.census.WithoutCounterpart, protoPath)
	}
}

// field records one field under (protoPrefix, jsonPrefix). The leaf rules are
// spec_census.go's, so the proto side of this census is exactly the Terraform
// lane's spec census.
func (w kubernetesSpecWalk) field(fd protoreflect.FieldDescriptor, protoPrefix, jsonPrefix string, withoutCounterpart bool) {
	protoPath := protoPrefix + "." + string(fd.Name())
	jsonPath := jsonPrefix + "." + fd.JSONName()
	withoutCounterpart = withoutCounterpart || specprojection.IsManifestOnlyField(fd)
	w.census.Nodes[protoPath] = jsonPath

	switch {
	case fd.IsMap():
		v := fd.MapValue()
		if v.Kind() == protoreflect.MessageKind {
			w.census.Messages[protoPath] = v.Message()
		}
		if v.Kind() != protoreflect.MessageKind || isOpaqueLeafMessage(string(v.Message().FullName())) || w.visited[v.Message().FullName()] {
			w.leaf(protoPath, jsonPath, withoutCounterpart)
			return
		}
		if specprojection.IsKubernetesListValuedMapField(fd) || specprojection.IsKubernetesMapValuedMapField(fd) {
			// The wrapper's one field is written in the wrapper's place:
			// its proto segment has no upstream segment.
			w.wrapped(v.Message(), protoPath, jsonPath, withoutCounterpart)
			return
		}
		w.message(v.Message(), protoPath, jsonPath, withoutCounterpart)
	case fd.Kind() == protoreflect.MessageKind:
		md := fd.Message()
		w.census.Messages[protoPath] = md
		switch {
		case isOpaqueLeafMessage(string(md.FullName())), md.Fields().Len() == 0, w.visited[md.FullName()]:
			w.leaf(protoPath, jsonPath, withoutCounterpart)
		default:
			w.message(md, protoPath, jsonPath, withoutCounterpart)
		}
	default:
		if fd.Kind() == protoreflect.StringKind && !fd.IsList() && !specprojection.IsKubernetesIntOrStringField(fd) {
			w.census.UnmarkedStrings[jsonPath] = true
		}
		w.leaf(protoPath, jsonPath, withoutCounterpart)
	}
}

func (w kubernetesSpecWalk) message(md protoreflect.MessageDescriptor, protoPath, jsonPath string, withoutCounterpart bool) {
	w.visited[md.FullName()] = true
	defer delete(w.visited, md.FullName())
	fields := md.Fields()
	for i := 0; i < fields.Len(); i++ {
		w.field(fields.Get(i), protoPath, jsonPath, withoutCounterpart)
	}
}

// wrapped walks a list- or map-valued map's wrapper message: its fields keep
// their proto segment and take the map field's JSON path as their own.
func (w kubernetesSpecWalk) wrapped(wrapper protoreflect.MessageDescriptor, protoPath, jsonPath string, withoutCounterpart bool) {
	w.visited[wrapper.FullName()] = true
	defer delete(w.visited, wrapper.FullName())
	fields := wrapper.Fields()
	for i := 0; i < fields.Len(); i++ {
		inner := fields.Get(i)
		// Re-root the inner field so its own segment collapses onto the
		// map field's JSON path.
		innerProto := protoPath + "." + string(inner.Name())
		w.census.Nodes[innerProto] = jsonPath
		switch {
		case inner.IsMap():
			v := inner.MapValue()
			if v.Kind() == protoreflect.MessageKind && !isOpaqueLeafMessage(string(v.Message().FullName())) && !w.visited[v.Message().FullName()] {
				w.message(v.Message(), innerProto, jsonPath, withoutCounterpart)
			} else {
				w.leaf(innerProto, jsonPath, withoutCounterpart)
			}
		case inner.Kind() == protoreflect.MessageKind:
			md := inner.Message()
			if isOpaqueLeafMessage(string(md.FullName())) || md.Fields().Len() == 0 || w.visited[md.FullName()] {
				w.leaf(innerProto, jsonPath, withoutCounterpart)
			} else {
				w.message(md, innerProto, jsonPath, withoutCounterpart)
			}
		default:
			w.leaf(innerProto, jsonPath, withoutCounterpart)
		}
	}
}

// translateSpecPath maps a judgment's proto path (a leaf or a subtree) onto
// the JSON grammar the Kubernetes lane matches in. A path the census does
// not know is returned unchanged, so the accounting's own staleness check
// reports it as matching no spec field.
func (c KubernetesSpecCensus) translateSpecPath(protoPath string) string {
	if j, ok := c.Nodes[protoPath]; ok {
		return j
	}
	return protoPath
}

// protoPathOf maps a JSON path back to the proto path a person writes in a
// manifest, for reporting. Several proto leaves can share one JSON path only
// through a wrapper, whose inner field is the one setting; the first in
// sorted order is returned.
func (c KubernetesSpecCensus) protoPathOf(jsonPath string) string {
	var best string
	for p, j := range c.Leaves {
		if j == jsonPath && (best == "" || p < best) {
			best = p
		}
	}
	if best == "" {
		return strings.TrimSpace(jsonPath)
	}
	return best
}
