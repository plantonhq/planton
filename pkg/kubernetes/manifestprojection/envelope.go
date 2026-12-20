package manifestprojection

import (
	"github.com/plantonhq/planton/pkg/refannotations"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/plantonhq/planton/shared/options"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// Envelope names the JSON keys of the spec fields that describe the object
// rather than its spec. An empty key means the kind has no such field: a
// cluster-scoped kind has no namespace, most kinds carry no labels,
// annotations or finalizers of their own, and a kind without a name field
// names its object after metadata.name.
type Envelope struct {
	NameKey        string
	NamespaceKey   string
	LabelsKey      string
	AnnotationsKey string
	FinalizersKey  string
}

// Namespaced reports whether the custom resource is namespaced.
func (e Envelope) Namespaced() bool { return e.NamespaceKey != "" }

// Keys lists the envelope's keys in metadata order: name, namespace, labels,
// annotations, finalizers.
func (e Envelope) Keys() []string {
	var keys []string
	for _, k := range []string{e.NameKey, e.NamespaceKey, e.LabelsKey, e.AnnotationsKey, e.FinalizersKey} {
		if k != "" {
			keys = append(keys, k)
		}
	}
	return keys
}

// Holds reports whether key is one of the envelope's keys, and so never part
// of the custom resource's spec.
func (e Envelope) Holds(key string) bool {
	if key == "" {
		return false
	}
	return key == e.NameKey || key == e.NamespaceKey || key == e.LabelsKey || key == e.AnnotationsKey || key == e.FinalizersKey
}

// EnvelopeOf reads a projection kind's envelope from its spec descriptor.
func EnvelopeOf(spec protoreflect.MessageDescriptor) Envelope {
	var e Envelope
	fields := spec.Fields()
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if refannotations.Of(fd).DefaultKind == catalogkind.CatalogKind_KubernetesNamespace {
			e.NamespaceKey = fd.JSONName()
			continue
		}
		switch ObjectMetadataOf(fd) {
		case options.KubernetesObjectMetadataField_object_name:
			e.NameKey = fd.JSONName()
		case options.KubernetesObjectMetadataField_object_labels:
			e.LabelsKey = fd.JSONName()
		case options.KubernetesObjectMetadataField_object_annotations:
			e.AnnotationsKey = fd.JSONName()
		case options.KubernetesObjectMetadataField_object_finalizers:
			e.FinalizersKey = fd.JSONName()
		}
	}
	return e
}

// ObjectMetadataOf returns the part of the object's metadata a field is marked
// to hold, or the unspecified value for an unmarked field.
func ObjectMetadataOf(fd protoreflect.FieldDescriptor) options.KubernetesObjectMetadataField {
	opts := fd.Options()
	if opts == nil {
		return options.KubernetesObjectMetadataField_kubernetes_object_metadata_field_unspecified
	}
	v, _ := proto.GetExtension(opts, options.E_KubernetesObjectMetadata).(options.KubernetesObjectMetadataField)
	return v
}
