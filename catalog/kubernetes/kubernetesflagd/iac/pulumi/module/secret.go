package module

import (
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/workloadsecret"
	"github.com/plantonhq/planton/pkg/kubernetes/workload"
	kubernetescorev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	kubernetesmeta "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/meta/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// envSecret materializes the secret env values of flagd's container and the
// pod's init containers into ONE <name>-env-secrets Secret, or, with
// pod.secretDelivery set to external-secrets, declares the ExternalSecret the
// operator fills from the store: the same objects a KubernetesDeployment's
// module writes. Returns nil when no container declares a secret. Terraform
// twin: kubernetes_secret_v1.env_secrets and kubectl_manifest.env_external_secret.
func envSecret(ctx *pulumi.Context, locals *Locals, provider pulumi.ProviderResource, deps []pulumi.ResourceOption) (pulumi.Resource, error) {
	opts := append([]pulumi.ResourceOption{pulumi.Provider(provider)}, deps...)
	if delivery := workload.ExternalSecretDelivery(locals.Spec.GetPod()); delivery != nil {
		entries, err := workload.CollectFlagdRemoteEnvSecrets(locals.Spec)
		if err != nil {
			return nil, errors.Wrap(err, "failed to collect the secrets external-secrets delivers")
		}
		// The operator writes the Secret when it reaches the store; the pod
		// waits for it on its own, so nothing here waits either.
		return nil, workloadsecret.NewEnvExternalSecret(ctx, workloadsecret.EnvExternalSecretArgs{
			Name:      locals.EnvSecretName,
			Namespace: locals.Namespace,
			Labels:    locals.Labels,
			Delivery:  delivery,
			Entries:   entries,
		}, opts...)
	}

	data := workload.CollectFlagdLiteralEnvSecrets(locals.Spec)
	if len(data) == 0 {
		return nil, nil
	}
	created, err := kubernetescorev1.NewSecret(ctx, locals.EnvSecretName, &kubernetescorev1.SecretArgs{
		Metadata: &kubernetesmeta.ObjectMetaArgs{
			Name:      pulumi.String(locals.EnvSecretName),
			Namespace: pulumi.String(locals.Namespace),
			Labels:    pulumi.ToStringMap(locals.Labels),
		},
		Type:       pulumi.String("Opaque"),
		StringData: pulumi.ToStringMap(data),
	}, opts...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create flagd env secret")
	}
	return created, nil
}

// imagePullSecret materializes the registry logins pod.imageRegistries
// declares into ONE kubernetes.io/dockerconfigjson Secret named
// <name>-image-pull, which the pod references beside any
// pod.imagePullSecrets. Returns nil when the pod declares no registry.
// Terraform twin: kubernetes_secret_v1.image_pull.
func imagePullSecret(ctx *pulumi.Context, locals *Locals, provider pulumi.ProviderResource, deps []pulumi.ResourceOption) (pulumi.Resource, error) {
	if locals.ImagePullSecretData == nil {
		return nil, nil
	}
	created, err := kubernetescorev1.NewSecret(ctx, locals.ImagePullSecretName, &kubernetescorev1.SecretArgs{
		Metadata: &kubernetesmeta.ObjectMetaArgs{
			Name:      pulumi.String(locals.ImagePullSecretName),
			Namespace: pulumi.String(locals.Namespace),
			Labels:    pulumi.ToStringMap(locals.Labels),
		},
		Type:       pulumi.String("kubernetes.io/dockerconfigjson"),
		StringData: pulumi.ToStringMap(locals.ImagePullSecretData),
	}, append([]pulumi.ResourceOption{pulumi.Provider(provider)}, deps...)...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create flagd image pull secret")
	}
	return created, nil
}
