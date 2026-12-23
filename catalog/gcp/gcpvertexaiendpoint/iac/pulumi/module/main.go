package module

import (
	"github.com/pkg/errors"
	gcpvertexaiendpointv1alpha1 "github.com/plantonhq/planton/catalog/gcp/gcpvertexaiendpoint/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/gcp/pulumigoogleprovider"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func Resources(ctx *pulumi.Context, iacInput *gcpvertexaiendpointv1alpha1.GcpVertexAiEndpointIacInput) error {
	locals := initializeLocals(ctx, iacInput)

	// An import knows the endpoint's location but not its region, and the
	// provider builds the address it calls from the region, so the provider
	// carries the spec's location (as the Terraform module's does).
	gcpProvider, err := pulumigoogleprovider.GetInRegion(ctx, iacInput.ProviderConfig,
		iacInput.Target.GetSpec().GetProjectId().GetValue(), iacInput.Target.GetSpec().GetLocation())
	if err != nil {
		return errors.Wrap(err, "failed to setup google provider")
	}

	if err := aiEndpoint(ctx, locals, gcpProvider); err != nil {
		return errors.Wrap(err, "failed to create vertex ai endpoint")
	}

	return nil
}
