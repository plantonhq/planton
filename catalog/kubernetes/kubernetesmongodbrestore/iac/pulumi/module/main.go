package module

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/pkg/errors"
	kubernetesmongodbrestorev1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesmongodbrestore/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/manifestcr"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/pulumikubernetesprovider"
	"github.com/plantonhq/planton/pkg/kubernetes/manifestprojection"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Resources creates one PerconaServerMongoDBRestore run.
//
// A Restore is a run, not a state: the operator drives it to ready or error
// exactly once and never reads its spec again. So the object is named after
// the resource plus a hash of its spec (Object): an unchanged declaration
// keeps the name and applies as a no-op, and a changed one (another backup, a
// later point in time) is a new object and a new run, while the finished one
// is deleted. Otherwise the object is the manifest's projection, verbatim.
//
// No await on the run itself: its outcome is the object's status, and a
// large restore outlasts any apply. The run starts only against a ready
// cluster, because the KubernetesMongodb apply waits for ready. Terraform
// equivalent: the hand-owned kubectl_manifest naming the object the same way.
func Resources(ctx *pulumi.Context, iacInput *kubernetesmongodbrestorev1alpha1.KubernetesMongodbRestoreIacInput) error {
	kubernetesProvider, err := pulumikubernetesprovider.GetWithKubernetesProviderConfig(
		ctx, iacInput.ProviderConfig, "kubernetes")
	if err != nil {
		return errors.Wrap(err, "failed to create kubernetes provider")
	}

	obj, err := Object(iacInput.Target)
	if err != nil {
		return err
	}
	if err := manifestcr.ApplyObject(ctx, obj, pulumi.Provider(kubernetesProvider), pulumi.DeleteBeforeReplace(true)); err != nil {
		return errors.Wrap(err, "failed to create the restore")
	}

	ctx.Export(OpRestoreName, pulumi.String(obj.Name))
	ctx.Export(OpNamespace, pulumi.String(obj.Namespace))
	return nil
}

// Object renders the run: the manifest's projection, named
// `<metadata.name>-<the first 8 hex digits of the spec's SHA-256>`. The spec
// is hashed as its JSON with sorted keys, the encoding Terraform's
// jsonencode writes, so both engines name the same run the same way.
func Object(target *kubernetesmongodbrestorev1alpha1.KubernetesMongodbRestore) (*manifestprojection.Object, error) {
	obj, err := manifestprojection.Render(target)
	if err != nil {
		return nil, errors.Wrap(err, "render the restore")
	}
	canonical, err := json.Marshal(obj.Spec)
	if err != nil {
		return nil, errors.Wrap(err, "encode the restore's spec")
	}
	sum := sha256.Sum256(canonical)
	obj.Name = obj.Name + "-" + hex.EncodeToString(sum[:])[:8]
	return obj, nil
}
