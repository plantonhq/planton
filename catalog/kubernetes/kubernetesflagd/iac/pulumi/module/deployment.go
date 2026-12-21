package module

import (
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/workloadreplicas"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/apiextensions"
	kubernetescorev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	kubernetesmeta "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/meta/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// deployment applies flagd's Deployment as pkg/kubernetes/workload renders
// it, the same object the OpenTofu module applies. It is registered untyped
// under the built-in type's token, so the resource is the one a typed
// Deployment was. This module adds only the replica count and who owns it.
func deployment(ctx *pulumi.Context, locals *Locals, provider pulumi.ProviderResource, deps []pulumi.ResourceOption) (pulumi.Resource, error) {
	spec := locals.Spec
	object := locals.Object

	// Replica count: the module holds the Deployment to `replicas` only while
	// it owns the size. With the inline HPA on, `replicas` is the floor the
	// Deployment is created at and the HPA owns the live count; unset without
	// it, Kubernetes or an external autoscaler does. Either way an apply never
	// moves the live count (workloadreplicas says why leaving the field out is
	// not enough).
	availability := spec.GetAvailability()
	var declaredReplicas *int32
	if availability != nil {
		declaredReplicas = availability.Replicas
	}
	replicas := workloadreplicas.For(declaredReplicas, availability.GetHorizontalPodAutoscaling().GetEnabled())
	replicas.SetOn(object.Spec)

	created, err := apiextensions.NewCustomResource(ctx, locals.Name, &apiextensions.CustomResourceArgs{
		ApiVersion: pulumi.String("apps/v1"),
		Kind:       pulumi.String("Deployment"),
		Metadata: &kubernetesmeta.ObjectMetaArgs{
			Name: pulumi.String(object.Name), Namespace: pulumi.String(object.Namespace), Labels: pulumi.ToStringMap(object.Labels),
		},
		OtherFields: kubernetes.UntypedArgs{"spec": object.Spec},
	}, append(append([]pulumi.ResourceOption{pulumi.Provider(provider)}, deps...), replicas.Options()...)...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create flagd deployment")
	}
	return created, nil
}

// service exposes the four flagd ports. Terraform twin:
// kubernetes_service_v1.flagd.
func service(ctx *pulumi.Context, locals *Locals, provider pulumi.ProviderResource, deps []pulumi.ResourceOption) error {
	serviceType := locals.Spec.GetServer().GetServiceType()
	if serviceType == "" {
		serviceType = "ClusterIP"
	}
	_, err := kubernetescorev1.NewService(ctx, locals.Name, &kubernetescorev1.ServiceArgs{
		Metadata: kubernetesmeta.ObjectMetaPtrInput(&kubernetesmeta.ObjectMetaArgs{
			Name: pulumi.String(locals.Name), Namespace: pulumi.String(locals.Namespace), Labels: pulumi.ToStringMap(serviceLabels(locals)),
		}),
		Spec: kubernetescorev1.ServiceSpecArgs{
			Type:     pulumi.String(serviceType),
			Selector: pulumi.ToStringMap(locals.SelectorLabels),
			Ports: kubernetescorev1.ServicePortArray{
				kubernetescorev1.ServicePortArgs{Name: pulumi.String("evaluation"), Port: pulumi.Int(locals.Port), TargetPort: pulumi.String("evaluation")},
				kubernetescorev1.ServicePortArgs{Name: pulumi.String("management"), Port: pulumi.Int(locals.ManagementPort), TargetPort: pulumi.String("management")},
				kubernetescorev1.ServicePortArgs{Name: pulumi.String("sync"), Port: pulumi.Int(locals.SyncPort), TargetPort: pulumi.String("sync")},
				kubernetescorev1.ServicePortArgs{Name: pulumi.String("ofrep"), Port: pulumi.Int(locals.OfrepPort), TargetPort: pulumi.String("ofrep")},
			},
		},
	}, append([]pulumi.ResourceOption{pulumi.Provider(provider)}, deps...)...)
	if err != nil {
		return errors.Wrap(err, "failed to create flagd service")
	}
	return nil
}

// serviceLabels are the Planton labels plus the pod selector labels: the
// ServiceMonitor selects the Service by them.
func serviceLabels(locals *Locals) map[string]string {
	labels := map[string]string{}
	for k, v := range locals.Labels {
		labels[k] = v
	}
	for k, v := range locals.SelectorLabels {
		labels[k] = v
	}
	return labels
}
