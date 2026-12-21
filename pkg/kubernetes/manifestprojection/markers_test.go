package manifestprojection_test

import (
	"testing"

	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/iac/specprojection"
	"github.com/plantonhq/planton/pkg/kubernetes/manifestprojection"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/plantonhq/planton/shared/options"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// TestProjectionMarkers_SitWhereTheyAreHonored walks every registered kind's
// spec, through every message it reaches, and holds the four projection
// markers to the one place each is honored: the manifest projection of a
// Kubernetes custom resource. A marker anywhere else would be read by no
// engine, so the field would reach its module in the wrong shape.
//
//   - kubernetes_object_metadata: a top-level map<string, string> of the spec
//     for labels and annotations, a top-level singular string for the name, a
//     top-level repeated string for the finalizers.
//   - kubernetes_int_or_string: a singular string field.
//   - kubernetes_list_valued_map: a map whose value is a message with exactly
//     one field, and that field repeated.
//   - kubernetes_map_valued_map: a map whose value is a message with exactly
//     one field, and that field a map.
//
// And each only where an engine honors it: anywhere in a projection kind's
// spec, and in any kind inside one of Kubernetes' own types from the exact
// library (specprojection.IsKubernetesAPIMessage), which every kind's
// projection renders in Kubernetes' spelling with its markers honored. A
// curated message that carries a marker may be used by projection kinds
// alone.
//
// kubernetes_int_or_string is the one marker that also says what a value
// IS, not only how a projection reshapes it: the text holds a Kubernetes
// IntOrString. So it sits on any Kubernetes kind's field whose value is one
// (a rollout's maxUnavailable, a disruption budget's minAvailable), in a
// curated message too: the manifest loaders read it to take a number where
// Kubernetes takes one (protobufyaml), and every projection mode writes the
// value as Kubernetes reads it. Only a Kubernetes kind carries it.
func TestProjectionMarkers_SitWhereTheyAreHonored(t *testing.T) {
	marked := 0
	for _, kind := range catalogkindreflect.KindsList() {
		msg, err := catalogkindreflect.NewInstance(kind)
		if err != nil {
			continue
		}
		specField := msg.ProtoReflect().Descriptor().Fields().ByName("spec")
		if specField == nil || specField.Kind() != protoreflect.MessageKind {
			continue
		}
		spec := specField.Message()
		projection := manifestprojection.ProjectionOf(kind) != nil
		meta, err := catalogkindreflect.KindMeta(kind)
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		kubernetesKind := meta.GetProvider() == catalogkind.CatalogProvider_kubernetes

		visited := map[protoreflect.FullName]bool{}
		var walk func(md protoreflect.MessageDescriptor, inKubernetesType bool)
		walk = func(md protoreflect.MessageDescriptor, inKubernetesType bool) {
			if visited[md.FullName()] {
				return
			}
			visited[md.FullName()] = true
			inKubernetesType = inKubernetesType || specprojection.IsKubernetesAPIMessage(md)
			fields := md.Fields()
			for i := 0; i < fields.Len(); i++ {
				fd := fields.Get(i)
				metadataPart := manifestprojection.ObjectMetadataOf(fd)
				objectMetadata := metadataPart != options.KubernetesObjectMetadataField_kubernetes_object_metadata_field_unspecified
				intOrString := specprojection.IsKubernetesIntOrStringField(fd)
				listValuedMap := specprojection.IsKubernetesListValuedMapField(fd)
				mapValuedMap := specprojection.IsKubernetesMapValuedMapField(fd)

				if objectMetadata || intOrString || listValuedMap || mapValuedMap {
					marked++
					if intOrString && !kubernetesKind {
						t.Errorf("%s: %s carries kubernetes_int_or_string, but %s is not a Kubernetes kind, so no value of it is a Kubernetes IntOrString", kind, fd.FullName(), kind)
					}
					if !projection && (objectMetadata || listValuedMap || mapValuedMap) && (objectMetadata || !inKubernetesType) {
						t.Errorf("%s: %s carries a projection marker, but %s is not a Kubernetes manifest projection kind and the field is not inside one of Kubernetes' own types, so no engine honors it", kind, fd.FullName(), kind)
					}
				}
				switch {
				case metadataPart == options.KubernetesObjectMetadataField_object_name:
					if !(md == spec && fd.Kind() == protoreflect.StringKind && !fd.IsList() && !fd.IsMap()) {
						t.Errorf("%s: kubernetes_object_metadata = object_name on %s, which is not a top-level singular string of the spec", kind, fd.FullName())
					}
				case metadataPart == options.KubernetesObjectMetadataField_object_finalizers:
					if !(md == spec && fd.Kind() == protoreflect.StringKind && fd.IsList()) {
						t.Errorf("%s: kubernetes_object_metadata = object_finalizers on %s, which is not a top-level repeated string of the spec", kind, fd.FullName())
					}
				case objectMetadata:
					if !(md == spec && fd.IsMap() && fd.MapValue().Kind() == protoreflect.StringKind) {
						t.Errorf("%s: kubernetes_object_metadata on %s, which is not a top-level map<string, string> of the spec", kind, fd.FullName())
					}
				}
				if intOrString && (fd.Kind() != protoreflect.StringKind || fd.IsList() || fd.IsMap()) {
					t.Errorf("%s: kubernetes_int_or_string on %s, which is not a singular string field", kind, fd.FullName())
				}
				if listValuedMap && !isListWrapperMap(fd) {
					t.Errorf("%s: kubernetes_list_valued_map on %s, which is not a map whose value message holds exactly one repeated field", kind, fd.FullName())
				}
				if mapValuedMap && !isMapWrapperMap(fd) {
					t.Errorf("%s: kubernetes_map_valued_map on %s, which is not a map whose value message holds exactly one map field", kind, fd.FullName())
				}
				if listValuedMap && mapValuedMap {
					t.Errorf("%s: %s carries both kubernetes_list_valued_map and kubernetes_map_valued_map; a wrapper holds a list or a map, never both", kind, fd.FullName())
				}

				switch {
				case fd.IsMap():
					if fd.MapValue().Kind() == protoreflect.MessageKind {
						walk(fd.MapValue().Message(), inKubernetesType)
					}
				case fd.Kind() == protoreflect.MessageKind:
					walk(fd.Message(), inKubernetesType)
				}
			}
		}
		walk(spec, false)
	}
	if marked == 0 {
		t.Fatal("no projection marker found in any kind; the walk is not reaching the specs")
	}
}

func isListWrapperMap(fd protoreflect.FieldDescriptor) bool {
	if !fd.IsMap() || fd.MapValue().Kind() != protoreflect.MessageKind {
		return false
	}
	wrapper := fd.MapValue().Message().Fields()
	return wrapper.Len() == 1 && wrapper.Get(0).IsList()
}

func isMapWrapperMap(fd protoreflect.FieldDescriptor) bool {
	if !fd.IsMap() || fd.MapValue().Kind() != protoreflect.MessageKind {
		return false
	}
	wrapper := fd.MapValue().Message().Fields()
	return wrapper.Len() == 1 && wrapper.Get(0).IsMap()
}
