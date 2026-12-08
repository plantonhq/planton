package module

import (
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/emailroutingaddress"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// emailRoutingAddress creates an account-scoped Email Routing destination
// address. Verification (clicking the emailed link) happens out-of-band.
func emailRoutingAddress(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) (*emailroutingaddress.EmailRoutingAddress, error) {
	spec := locals.CloudflareEmailRoutingAddress.Spec

	args := &emailroutingaddress.EmailRoutingAddressArgs{
		AccountId: pulumi.String(spec.AccountId),
		Email:     pulumi.String(spec.Email),
	}
	// Explicit verification-state override; empty leaves the state to the
	// normal emailed-link flow.
	if spec.Status != "" {
		args.Status = pulumi.String(spec.Status)
	}
	created, err := emailroutingaddress.NewEmailRoutingAddress(
		ctx,
		"email-routing-address",
		args,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create cloudflare email routing address")
	}

	ctx.Export(OpAddressId, created.ID())
	ctx.Export(OpEmail, created.Email)
	ctx.Export(OpVerified, created.Verified)
	ctx.Export(OpCreated, created.Created)

	return created, nil
}
