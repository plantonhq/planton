package module

import (
	"github.com/pkg/errors"
	kubernetesmongodbbackupv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesmongodbbackup/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/manifestcr"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/pulumikubernetesprovider"
	"github.com/plantonhq/planton/pkg/kubernetes/manifestprojection"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// DeleteTimeout bounds a destroy: the operator runs the object's finalizers
// first (it releases the backup lock and, with percona.com/delete-backup,
// deletes the data from storage). The Terraform module's timeouts.delete
// matches it.
const DeleteTimeout = "30m"

// Resources creates one PerconaServerMongoDBBackup, named exactly as the
// resource: the name a KubernetesMongodbRestore references.
//
// The operator takes a backup once and never re-reads its spec, so a changed
// spec replaces the object (ReplaceOnChanges on spec, DeleteBeforeReplace
// because the name stays the same): the old object's own finalizers decide
// whether its data goes, then the new one takes a new backup. A change to
// the finalizers alone is applied in place; the replacement is keyed on the
// spec, never on the whole object, so turning the delete finalizer off never
// deletes the data it was meant to keep.
//
// No await on the backup itself: its outcome is the object's status, and a
// restore that references it waits for it on its own. Terraform equivalent:
// the hand-owned kubectl_manifest with replace_triggered_by on a spec
// tracker.
func Resources(ctx *pulumi.Context, iacInput *kubernetesmongodbbackupv1alpha1.KubernetesMongodbBackupIacInput) error {
	kubernetesProvider, err := pulumikubernetesprovider.GetWithKubernetesProviderConfig(
		ctx, iacInput.ProviderConfig, "kubernetes")
	if err != nil {
		return errors.Wrap(err, "failed to create kubernetes provider")
	}

	obj, err := manifestprojection.Render(iacInput.Target)
	if err != nil {
		return errors.Wrap(err, "render the backup")
	}
	if err := manifestcr.ApplyObject(ctx, obj,
		pulumi.Provider(kubernetesProvider),
		pulumi.ReplaceOnChanges([]string{"spec"}),
		pulumi.DeleteBeforeReplace(true),
		pulumi.Timeouts(&pulumi.CustomTimeouts{Delete: DeleteTimeout}),
	); err != nil {
		return errors.Wrap(err, "failed to create the backup")
	}

	ctx.Export(OpBackupName, pulumi.String(obj.Name))
	ctx.Export(OpNamespace, pulumi.String(obj.Namespace))
	return nil
}
