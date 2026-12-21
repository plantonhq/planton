package module

import (
	"github.com/pkg/errors"
	kubernetesjobv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesjob/v1alpha1"
	"github.com/plantonhq/planton/pkg/kubernetes/workload"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	KubernetesJob *kubernetesjobv1alpha1.KubernetesJob

	// Object is the workload object this module applies (pkg/kubernetes/workload).
	Object    *workload.Object
	Namespace string

	// SelectorLabels identify this workload's pods. The Job controller adds its
	// own controller-uid/job-name labels for pod ownership; these are OUR labels
	// (app/resource_name), stamped on the pod template through the shared pod
	// builder, so `kubectl get pods -l` and `kubectl logs -l` with them find this
	// Job's pods without knowing controller internals.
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

func initializeLocals(ctx *pulumi.Context, iacInput *kubernetesjobv1alpha1.KubernetesJobIacInput) (*Locals, error) {
	locals := &Locals{}

	locals.KubernetesJob = iacInput.Target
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
	ctx.Export(OpJobName, pulumi.String(target.Metadata.Name))

	// Selector labels exported as a deterministic "k=v,k=v" string so post-run
	// inspection (`kubectl get pods -l`, `kubectl logs -l`) works without
	// re-deriving the labeling convention.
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
