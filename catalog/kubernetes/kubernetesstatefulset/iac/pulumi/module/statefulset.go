package module

import (
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/workloadreplicas"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/apiextensions"
	kubernetescorev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	metav1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/meta/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// statefulSet applies the apps/v1 StatefulSet pkg/kubernetes/workload
// renders from the spec, the same object the OpenTofu module applies. It is
// registered untyped under the built-in type's token, so the resource is the
// one a typed StatefulSet was. This module adds only what is Pulumi's own:
// the replica count and who owns it, forced server-side apply, and the order
// after the governing Service.
func statefulSet(ctx *pulumi.Context, locals *Locals,
	kubernetesProvider pulumi.ProviderResource, createdService *kubernetescorev1.Service,
	namespaceDeps []pulumi.ResourceOption) error {

	spec := locals.KubernetesStatefulSet.Spec
	object := locals.Object

	// Replica count: scaling stateful members is application-aware work (data
	// sync, quorum changes), so there is deliberately no inline HPA on this kind.
	// Set, `replicas` is the size every apply holds; unset, Kubernetes or an
	// external autoscaler owns the size and an apply never moves the live count
	// (workloadreplicas says why leaving the field out is not enough).
	var declaredReplicas *int32
	if spec.GetAvailability() != nil {
		declaredReplicas = spec.GetAvailability().Replicas
	}
	replicas := workloadreplicas.For(declaredReplicas, false)
	replicas.SetOn(object.Spec)

	stsOpts := append([]pulumi.ResourceOption{
		pulumi.Provider(kubernetesProvider),
		pulumi.DependsOn([]pulumi.Resource{createdService}),
	}, namespaceDeps...)
	stsOpts = append(stsOpts, replicas.Options()...)
	_, err := apiextensions.NewCustomResource(ctx,
		locals.KubernetesStatefulSet.Metadata.Name,
		&apiextensions.CustomResourceArgs{
			ApiVersion: pulumi.String("apps/v1"),
			Kind:       pulumi.String("StatefulSet"),
			Metadata: &metav1.ObjectMetaArgs{
				Name:      pulumi.String(object.Name),
				Namespace: pulumi.String(object.Namespace),
				Labels:    pulumi.ToStringMap(object.Labels),
				Annotations: pulumi.StringMap{
					// Force server-side apply to take ownership of fields on conflicts —
					// without it, a previously kubectl-managed stateful set blocks updates.
					"pulumi.com/patchForce": pulumi.String("true"),
				},
			},
			OtherFields: kubernetes.UntypedArgs{"spec": object.Spec},
		},
		stsOpts...)
	if err != nil {
		return errors.Wrap(err, "failed to create stateful set")
	}

	return nil
}
