package module

import (
	"github.com/pkg/errors"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/apiextensions"
	metav1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/meta/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// daemonSet applies the apps/v1 DaemonSet pkg/kubernetes/workload renders
// from the spec, the same object the OpenTofu module applies. It is
// registered untyped under the built-in type's token, so the resource is the
// one a typed DaemonSet was. A DaemonSet runs one pod per eligible node, so
// it has no replica count.
func daemonSet(ctx *pulumi.Context, locals *Locals,
	kubernetesProvider pulumi.ProviderResource, namespaceDeps []pulumi.ResourceOption) error {

	object := locals.Object
	dsOpts := append([]pulumi.ResourceOption{pulumi.Provider(kubernetesProvider)}, namespaceDeps...)
	_, err := apiextensions.NewCustomResource(ctx,
		locals.KubernetesDaemonSet.Metadata.Name,
		&apiextensions.CustomResourceArgs{
			ApiVersion: pulumi.String("apps/v1"),
			Kind:       pulumi.String("DaemonSet"),
			Metadata: &metav1.ObjectMetaArgs{
				Name:      pulumi.String(object.Name),
				Namespace: pulumi.String(object.Namespace),
				Labels:    pulumi.ToStringMap(object.Labels),
				Annotations: pulumi.StringMap{
					// Force server-side apply to take ownership of fields on conflicts —
					// without it, a previously kubectl-managed daemon set blocks updates.
					"pulumi.com/patchForce": pulumi.String("true"),
				},
			},
			OtherFields: kubernetes.UntypedArgs{"spec": object.Spec},
		},
		dsOpts...)
	if err != nil {
		return errors.Wrap(err, "failed to create daemon set")
	}

	return nil
}
