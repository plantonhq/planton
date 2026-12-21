package module

import (
	"github.com/pkg/errors"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/apiextensions"
	metav1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/meta/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// cronJob applies the batch/v1 CronJob pkg/kubernetes/workload renders from
// the spec, the same object the OpenTofu module applies. It is registered
// untyped under the built-in type's token, so the resource is the one a typed
// CronJob was.
//
// CronJobs are mutable (the controller reads the template only when it starts
// a run), so unlike Jobs no replace-on-change options are needed.
func cronJob(ctx *pulumi.Context, locals *Locals,
	kubernetesProvider pulumi.ProviderResource, namespaceDeps []pulumi.ResourceOption) (pulumi.Resource, error) {

	object := locals.Object
	cronJobOpts := append([]pulumi.ResourceOption{pulumi.Provider(kubernetesProvider)}, namespaceDeps...)
	createdCronJob, err := apiextensions.NewCustomResource(ctx,
		locals.KubernetesCronJob.Metadata.Name,
		&apiextensions.CustomResourceArgs{
			ApiVersion: pulumi.String("batch/v1"),
			Kind:       pulumi.String("CronJob"),
			Metadata: &metav1.ObjectMetaArgs{
				Name:      pulumi.String(object.Name),
				Namespace: pulumi.String(object.Namespace),
				Labels:    pulumi.ToStringMap(object.Labels),
			},
			OtherFields: kubernetes.UntypedArgs{"spec": object.Spec},
		},
		cronJobOpts...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create cron job")
	}

	return createdCronJob, nil
}
