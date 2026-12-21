package module

import (
	"github.com/pkg/errors"
	kuberneteskarpenternodepoolv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kuberneteskarpenternodepool/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/manifestcr"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/pulumikubernetesprovider"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Resources creates one cluster-scoped Karpenter NodePool (karpenter.sh/v1).
//
// The object is the manifest's projection (manifestcr), the same one the
// generated Terraform module applies: the spec is Karpenter's NodePool spec
// under its own keys (template.metadata, template.spec, disruption, limits,
// weight, replicas), so every field the spec gains reaches the object with no
// change here. The Pulumi resource is named after the object, under the
// NodePool's own type token, so a stack keeps the same resource across
// module versions and Karpenter never sees its pool replaced (a replaced
// pool drains its nodes).
//
// No await: the NodePool is configuration Karpenter consumes; nodes launch
// when pods need them. Terraform equivalent: kubectl_manifest without a wait.
func Resources(ctx *pulumi.Context, iacInput *kuberneteskarpenternodepoolv1alpha1.KubernetesKarpenterNodePoolIacInput) error {
	kubernetesProvider, err := pulumikubernetesprovider.GetWithKubernetesProviderConfig(
		ctx, iacInput.ProviderConfig, "kubernetes")
	if err != nil {
		return errors.Wrap(err, "failed to set up kubernetes provider")
	}

	obj, err := manifestcr.Apply(ctx, iacInput.Target, pulumi.Provider(kubernetesProvider))
	if err != nil {
		return errors.Wrap(err, "failed to create node pool")
	}

	ctx.Export(OpNodePoolName, pulumi.String(obj.Name))
	return nil
}
