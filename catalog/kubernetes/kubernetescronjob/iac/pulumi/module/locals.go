package module

import (
	"github.com/pkg/errors"
	kubernetescronjobv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetescronjob/v1alpha1"
	"github.com/plantonhq/planton/pkg/kubernetes/workload"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	KubernetesCronJob *kubernetescronjobv1alpha1.KubernetesCronJob

	// Object is the workload object this module applies (pkg/kubernetes/workload).
	Object    *workload.Object
	Namespace string

	// Labels are the full governance label set stamped on every created object
	// and on the pod template of every scheduled run's Job (workload identity +
	// Planton resource tracking).
	Labels map[string]string

	// Computed satellite resource names, prefixed with metadata.name so multiple
	// instances sharing a namespace never collide.
	EnvSecretName       string
	ImagePullSecretName string
	ImagePullSecretData map[string]string
}

func initializeLocals(ctx *pulumi.Context, iacInput *kubernetescronjobv1alpha1.KubernetesCronJobIacInput) (*Locals, error) {
	locals := &Locals{}

	locals.KubernetesCronJob = iacInput.Target
	target := iacInput.Target

	if target.Spec.JobTemplate == nil || target.Spec.JobTemplate.Container == nil ||
		target.Spec.JobTemplate.Container.App == nil || target.Spec.JobTemplate.Container.App.Image == nil {
		return nil, errors.New("spec.job_template.container.app.image is required")
	}

	// The workload object, rendered once for both engines. Every object this
	// module creates beside it carries its labels.
	object, err := workload.Render(target)
	if err != nil {
		return nil, err
	}
	locals.Object = object
	locals.Labels = object.Labels

	locals.Namespace = target.Spec.Namespace.GetValue()
	ctx.Export(OpNamespace, pulumi.String(locals.Namespace))
	ctx.Export(OpCronJobName, pulumi.String(target.Metadata.Name))

	// The schedule is exported so dependents and audits read the deployed truth
	// from outputs rather than from the spec.
	ctx.Export(OpSchedule, pulumi.String(target.Spec.Schedule))

	locals.EnvSecretName = workload.EnvSecretName(target.Metadata.Name, target.Spec.GetJobTemplate().GetPod())
	locals.ImagePullSecretName = workload.ImagePullSecretName(target.Metadata.Name)

	// The image-pull Secret's data comes from the workload's OWN spec — the registry
	// logins declared on pod.image_registries — and from nowhere else. Nil when the
	// pod declares none: a public image, or a same-cloud registry the cluster's own
	// identity reaches, or a Secret declared beside the workload and named in
	// pod.image_pull_secrets, all need no Secret from this module.
	imagePullSecretData, err := workload.ImagePullSecretData(target.Spec.JobTemplate.Pod)
	if err != nil {
		return nil, err
	}
	locals.ImagePullSecretData = imagePullSecretData

	return locals, nil
}
