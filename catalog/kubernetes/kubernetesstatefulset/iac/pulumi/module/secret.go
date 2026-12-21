package module

import (
	"github.com/pkg/errors"
	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/workloadsecret"
	"github.com/plantonhq/planton/pkg/kubernetes/workload"
	kubernetescorev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	metav1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/meta/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// secret materializes the workload's secret env values into ONE workload-scoped
// Kubernetes Secret, collected across the app container, every sidecar, and
// every init container. Secrets referenced from existing Kubernetes Secrets
// (secretRef) are wired directly as env references and never pass through here.
func secret(ctx *pulumi.Context, locals *Locals, kubernetesProvider pulumi.ProviderResource, namespaceDeps []pulumi.ResourceOption) error {
	spec := locals.KubernetesStatefulSet.Spec

	secretSourceContainers := make([]*kubernetesv1.WorkloadContainer, 0, 2+len(spec.Container.Sidecars))
	secretSourceContainers = append(secretSourceContainers, spec.Container.App)
	secretSourceContainers = append(secretSourceContainers, spec.Container.Sidecars...)
	if spec.Pod != nil {
		secretSourceContainers = append(secretSourceContainers, spec.Pod.InitContainers...)
	}

	opts := append([]pulumi.ResourceOption{pulumi.Provider(kubernetesProvider)}, namespaceDeps...)

	// Through external-secrets, the operator writes the Secret from the store;
	// the module declares only where each value lives, never a value.
	if delivery := workload.ExternalSecretDelivery(spec.Pod); delivery != nil {
		entries, err := workload.CollectRemoteEnvSecrets(secretSourceContainers...)
		if err != nil {
			return errors.Wrap(err, "failed to collect the secrets external-secrets delivers")
		}
		return workloadsecret.NewEnvExternalSecret(ctx, workloadsecret.EnvExternalSecretArgs{
			Name:      locals.EnvSecretName,
			Namespace: locals.Namespace,
			Labels:    locals.Labels,
			Delivery:  delivery,
			Entries:   entries,
		}, opts...)
	}

	dataMap := workload.CollectLiteralEnvSecrets(secretSourceContainers...)
	if len(dataMap) == 0 {
		return nil
	}

	secretArgs := &kubernetescorev1.SecretArgs{
		Metadata: &metav1.ObjectMetaArgs{
			Name:      pulumi.String(locals.EnvSecretName),
			Namespace: pulumi.String(locals.Namespace),
			Labels:    pulumi.ToStringMap(locals.Labels),
		},
		Type:       pulumi.String("Opaque"),
		StringData: pulumi.ToStringMap(dataMap),
	}

	_, err := kubernetescorev1.NewSecret(ctx,
		locals.EnvSecretName,
		secretArgs,
		opts...)
	if err != nil {
		return errors.Wrap(err, "failed to create env secret resource")
	}

	return nil
}
