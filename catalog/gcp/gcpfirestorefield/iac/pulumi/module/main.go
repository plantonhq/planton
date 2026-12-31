package module

import (
	"github.com/pkg/errors"
	gcpfirestorefieldv1alpha1 "github.com/plantonhq/planton/catalog/gcp/gcpfirestorefield/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/gcp/pulumigoogleprovider"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Resources writes one Firestore field's settings: its single-field index
// configuration and its TTL policy.
func Resources(ctx *pulumi.Context, iacInput *gcpfirestorefieldv1alpha1.GcpFirestoreFieldIacInput) error {
	locals := initializeLocals(ctx, iacInput)

	gcpProvider, err := pulumigoogleprovider.Get(ctx, iacInput.ProviderConfig, iacInput.Target.GetSpec().GetProjectId().GetValue())
	if err != nil {
		return errors.Wrap(err, "failed to setup google provider")
	}

	if err := firestoreField(ctx, locals, gcpProvider); err != nil {
		return errors.Wrap(err, "failed to configure firestore field")
	}

	return nil
}
