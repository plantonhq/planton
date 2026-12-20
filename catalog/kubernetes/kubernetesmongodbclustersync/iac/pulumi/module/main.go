package module

import (
	"github.com/pkg/errors"
	kubernetesmongodbclustersyncv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesmongodbclustersync/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/manifestcr"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/pulumikubernetesprovider"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Resources creates one PerconaServerMongoDBClusterSync.
//
// The object is the manifest's projection (manifestcr), the same one the
// generated Terraform module applies: the source, the target cluster, the
// mode and the PCSM pod settings reach the custom resource verbatim under
// their upstream keys, and `namespace` becomes metadata.namespace. Every
// field the spec gains reaches the object with no change here.
//
// No await: the operator starts PCSM, which copies the source for as long as
// the data takes, then follows its changes until the sync is finalized.
// Progress is the object's status (state, lag, the initial copy's size). The
// target cluster is ready before this applies, because the KubernetesMongodb
// apply waits for it. Terraform equivalent: kubectl_manifest without a wait.
func Resources(ctx *pulumi.Context, iacInput *kubernetesmongodbclustersyncv1alpha1.KubernetesMongodbClusterSyncIacInput) error {
	kubernetesProvider, err := pulumikubernetesprovider.GetWithKubernetesProviderConfig(
		ctx, iacInput.ProviderConfig, "kubernetes")
	if err != nil {
		return errors.Wrap(err, "failed to create kubernetes provider")
	}

	obj, err := manifestcr.Apply(ctx, iacInput.Target, pulumi.Provider(kubernetesProvider))
	if err != nil {
		return errors.Wrap(err, "failed to create the cluster sync")
	}

	ctx.Export(OpClusterSyncName, pulumi.String(obj.Name))
	ctx.Export(OpNamespace, pulumi.String(obj.Namespace))
	return nil
}
