package workload

import (
	"encoding/json"

	"github.com/pkg/errors"
	kubernetescronjobv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetescronjob/v1alpha1"
	kubernetesdaemonsetv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesdaemonset/v1alpha1"
	kubernetesdeploymentv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesdeployment/v1alpha1"
	kubernetesflagdv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesflagd/v1alpha1"
	kubernetesjobv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesjob/v1alpha1"
	kubernetesstatefulsetv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesstatefulset/v1alpha1"
	"github.com/plantonhq/planton/shared/catalogkind"
	"google.golang.org/protobuf/proto"
)

// Object is the one built-in Kubernetes object a workload kind applies, in
// Kubernetes JSON.
type Object struct {
	APIVersion  string
	Kind        string
	Name        string
	Namespace   string
	Labels      map[string]string
	Annotations map[string]string
	// Spec is the object's spec, keyed by Kubernetes' own JSON keys and
	// holding JSON values only (string, float64, bool, []any, map[string]any),
	// the form a tfvars writer and Pulumi both take. It never holds
	// `replicas`: the workload's size is owned outside the object (see the
	// package doc).
	Spec map[string]any
}

// Manifest returns the whole object: apiVersion, kind, metadata (name,
// namespace, labels, and annotations when there are any) and spec.
func (o *Object) Manifest() map[string]any {
	metadata := map[string]any{
		"name":      o.Name,
		"namespace": o.Namespace,
		"labels":    stringMapAny(o.Labels),
	}
	if len(o.Annotations) > 0 {
		metadata["annotations"] = stringMapAny(o.Annotations)
	}
	return map[string]any{
		"apiVersion": o.APIVersion,
		"kind":       o.Kind,
		"metadata":   metadata,
		"spec":       o.Spec,
	}
}

// Render builds the workload object a kind's manifest applies. It takes the
// manifest itself (KubernetesDeployment, KubernetesStatefulSet,
// KubernetesDaemonSet, KubernetesJob, KubernetesCronJob or KubernetesFlagd),
// with every reference already resolved to its value, as the platform does
// before any module runs. The object's apiVersion and kind are the kind's
// kubernetes_workload_object in the kind registry; Render refuses to return
// any other.
func Render(manifest proto.Message) (*Object, error) {
	var (
		kind catalogkind.CatalogKind
		obj  *Object
		err  error
	)
	switch m := manifest.(type) {
	case *kubernetesdeploymentv1alpha1.KubernetesDeployment:
		kind = catalogkind.CatalogKind_KubernetesDeployment
		obj, err = renderDeployment(m)
	case *kubernetesstatefulsetv1alpha1.KubernetesStatefulSet:
		kind = catalogkind.CatalogKind_KubernetesStatefulSet
		obj, err = renderStatefulSet(m)
	case *kubernetesdaemonsetv1alpha1.KubernetesDaemonSet:
		kind = catalogkind.CatalogKind_KubernetesDaemonSet
		obj, err = renderDaemonSet(m)
	case *kubernetesjobv1alpha1.KubernetesJob:
		kind = catalogkind.CatalogKind_KubernetesJob
		obj, err = renderJob(m)
	case *kubernetescronjobv1alpha1.KubernetesCronJob:
		kind = catalogkind.CatalogKind_KubernetesCronJob
		obj, err = renderCronJob(m)
	case *kubernetesflagdv1alpha1.KubernetesFlagd:
		kind = catalogkind.CatalogKind_KubernetesFlagd
		obj, err = renderFlagd(m)
	default:
		return nil, errors.Errorf("%s does not render a workload object", manifest.ProtoReflect().Descriptor().FullName())
	}
	if err != nil {
		return nil, errors.Wrapf(err, "render the %s workload object", kind)
	}
	if obj.Spec, err = jsonValues(obj.Spec); err != nil {
		return nil, errors.Wrapf(err, "render the %s workload object", kind)
	}
	want := WorkloadObjectOf(kind)
	if want == nil {
		return nil, errors.Errorf("%s sets no kubernetes_workload_object in the kind registry", kind)
	}
	if obj.APIVersion != want.GetApiVersion() || obj.Kind != want.GetKind() {
		return nil, errors.Errorf("%s renders %s %s, but the kind registry names %s %s",
			kind, obj.APIVersion, obj.Kind, want.GetApiVersion(), want.GetKind())
	}
	return obj, nil
}

// jsonValues rewrites a rendered map in JSON values only: the renderer
// writes Go ints and string maps where it builds values itself.
func jsonValues(m map[string]any) (map[string]any, error) {
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// WorkloadObjectOf returns a kind's kubernetes_workload_object, or nil when
// the kind applies no rendered workload object. It reads the kind enum's
// options directly, so callers need not link the registry's message map.
func WorkloadObjectOf(kind catalogkind.CatalogKind) *catalogkind.KubernetesWorkloadObject {
	value := kind.Descriptor().Values().ByNumber(kind.Number())
	if value == nil || value.Options() == nil {
		return nil
	}
	meta, _ := proto.GetExtension(value.Options(), catalogkind.E_KindMeta).(*catalogkind.CatalogKindMeta)
	return meta.GetKubernetesWorkloadObject()
}
