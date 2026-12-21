package module

import (
	"github.com/pkg/errors"
	kubernetesdaemonsetv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesdaemonset/v1alpha1"
	"github.com/plantonhq/planton/pkg/kubernetes/workload"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	KubernetesDaemonSet *kubernetesdaemonsetv1alpha1.KubernetesDaemonSet

	// Object is the workload object this module applies (pkg/kubernetes/workload).
	Object    *workload.Object
	Namespace string

	// SelectorLabels are the immutable pod-selection identity of this workload.
	// They key off metadata.name so multiple daemon sets coexist in one namespace
	// without cross-selecting each other's pods. Selectors are immutable on
	// apps/v1 DaemonSets, so nothing mutable may ever join this set.
	SelectorLabels map[string]string

	// Labels are the full governance label set stamped on every created object
	// (selector labels + Planton resource tracking).
	Labels map[string]string

	// Computed satellite resource names, prefixed with metadata.name so multiple
	// instances sharing a namespace never collide.
	EnvSecretName       string
	ImagePullSecretName string
	ImagePullSecretData map[string]string
}

func initializeLocals(ctx *pulumi.Context, iacInput *kubernetesdaemonsetv1alpha1.KubernetesDaemonSetIacInput) (*Locals, error) {
	locals := &Locals{}

	locals.KubernetesDaemonSet = iacInput.Target
	target := iacInput.Target

	if target.Spec.Container == nil || target.Spec.Container.App == nil || target.Spec.Container.App.Image == nil {
		return nil, errors.New("spec.container.app.image is required")
	}

	// The workload object, rendered once for both engines. Every object this
	// module creates beside it carries its labels.
	object, err := workload.Render(target)
	if err != nil {
		return nil, err
	}
	locals.Object = object
	locals.Labels = object.Labels
	locals.SelectorLabels = workload.SelectorLabels(target.Metadata.Name)

	locals.Namespace = target.Spec.Namespace.GetValue()
	ctx.Export(OpNamespace, pulumi.String(locals.Namespace))
	ctx.Export(OpDaemonSetName, pulumi.String(target.Metadata.Name))

	// Selector labels exported as a deterministic "k=v,k=v" string so downstream
	// resources (NetworkPolicies, sibling workloads' anti-affinity, kubectl -l) can
	// consume them without re-deriving the labeling convention. DaemonSets have no
	// Service, so this and the object identity are the whole composition surface.
	ctx.Export(OpSelectorLabels, pulumi.String(workload.FormatSelector(locals.SelectorLabels)))

	locals.EnvSecretName = workload.EnvSecretName(target.Metadata.Name, target.Spec.Pod)
	locals.ImagePullSecretName = workload.ImagePullSecretName(target.Metadata.Name)

	// The image-pull Secret's data comes from the workload's OWN spec — the registry
	// logins declared on pod.image_registries — and from nowhere else. Nil when the
	// pod declares none: a public image, or a same-cloud registry the cluster's own
	// identity reaches, or a Secret declared beside the workload and named in
	// pod.image_pull_secrets, all need no Secret from this module.
	imagePullSecretData, err := workload.ImagePullSecretData(target.Spec.Pod)
	if err != nil {
		return nil, err
	}
	locals.ImagePullSecretData = imagePullSecretData

	return locals, nil
}
