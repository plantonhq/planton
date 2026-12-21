package module

import (
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/workloadreplicas"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/apiextensions"
	metav1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/meta/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// deployment applies the apps/v1 Deployment pkg/kubernetes/workload renders
// from the spec, the same object the OpenTofu module applies. It is
// registered untyped under the built-in type's token, so the resource is the
// one a typed Deployment was. This module adds only what is Pulumi's own:
// the replica count and who owns it, and forced server-side apply.
func deployment(ctx *pulumi.Context, locals *Locals,
	kubernetesProvider pulumi.ProviderResource, namespaceDeps []pulumi.ResourceOption) (pulumi.Resource, error) {

	spec := locals.KubernetesDeployment.Spec
	object := locals.Object

	// Replica count: the module holds the Deployment to `replicas` only while it
	// owns the size. With the inline HPA on, `replicas` is the floor the
	// Deployment is created at and the HPA owns the live count; unset without
	// it, Kubernetes or an external autoscaler does. Either way an apply never
	// moves the live count (workloadreplicas says why leaving the field out is
	// not enough).
	var declaredReplicas *int32
	if spec.GetAvailability() != nil {
		declaredReplicas = spec.GetAvailability().Replicas
	}
	replicas := workloadreplicas.For(declaredReplicas,
		spec.GetAvailability().GetHorizontalPodAutoscaling().GetEnabled())
	replicas.SetOn(object.Spec)

	deployOpts := append([]pulumi.ResourceOption{pulumi.Provider(kubernetesProvider)}, namespaceDeps...)
	deployOpts = append(deployOpts, replicas.Options()...)
	createdDeployment, err := apiextensions.NewCustomResource(ctx,
		locals.KubernetesDeployment.Metadata.Name,
		&apiextensions.CustomResourceArgs{
			ApiVersion: pulumi.String("apps/v1"),
			Kind:       pulumi.String("Deployment"),
			Metadata: &metav1.ObjectMetaArgs{
				Name:      pulumi.String(object.Name),
				Namespace: pulumi.String(object.Namespace),
				Labels:    pulumi.ToStringMap(object.Labels),
				Annotations: pulumi.StringMap{
					// Force server-side apply to take ownership of fields on conflicts —
					// without it, a previously kubectl-managed deployment blocks updates.
					"pulumi.com/patchForce": pulumi.String("true"),
				},
			},
			OtherFields: kubernetes.UntypedArgs{"spec": object.Spec},
		},
		deployOpts...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create deployment")
	}

	return createdDeployment, nil
}
