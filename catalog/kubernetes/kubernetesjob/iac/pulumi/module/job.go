package module

import (
	"github.com/pkg/errors"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/apiextensions"
	metav1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/meta/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// job applies the batch/v1 Job pkg/kubernetes/workload renders from the
// spec, the same object the OpenTofu module applies. It is registered
// untyped under the built-in type's token, so the resource is the one a typed
// Job was.
func job(ctx *pulumi.Context, locals *Locals,
	kubernetesProvider pulumi.ProviderResource, namespaceDeps []pulumi.ResourceOption) (pulumi.Resource, error) {

	object := locals.Object
	jobOpts := append([]pulumi.ResourceOption{
		pulumi.Provider(kubernetesProvider),
		// Job specs are immutable after creation (only parallelism and suspend are
		// mutable), so any spec change must replace the Job rather than patch it.
		pulumi.ReplaceOnChanges([]string{"spec"}),
		// The Job carries a fixed name; the old object must be deleted before the
		// replacement is created or the names collide.
		pulumi.DeleteBeforeReplace(true),
	}, namespaceDeps...)
	createdJob, err := apiextensions.NewCustomResource(ctx,
		locals.KubernetesJob.Metadata.Name,
		&apiextensions.CustomResourceArgs{
			ApiVersion: pulumi.String("batch/v1"),
			Kind:       pulumi.String("Job"),
			Metadata: &metav1.ObjectMetaArgs{
				Name:      pulumi.String(object.Name),
				Namespace: pulumi.String(object.Namespace),
				Labels:    pulumi.ToStringMap(object.Labels),
			},
			OtherFields: kubernetes.UntypedArgs{"spec": object.Spec},
		},
		jobOpts...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create job")
	}

	return createdJob, nil
}
