package module

import (
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/customhostnamefallbackorigin"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// fallbackOrigin sets the default origin all of a SaaS zone's custom hostnames route
// to (one per zone).
func fallbackOrigin(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) error {
	spec := locals.CloudflareCustomHostnameFallbackOrigin.Spec

	created, err := customhostnamefallbackorigin.NewCustomHostnameFallbackOrigin(
		ctx,
		"custom-hostname-fallback-origin",
		&customhostnamefallbackorigin.CustomHostnameFallbackOriginArgs{
			ZoneId: pulumi.String(spec.ZoneId.GetValue()),
			Origin: pulumi.String(spec.Origin.GetValue()),
		},
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return errors.Wrap(err, "failed to create cloudflare custom hostname fallback origin")
	}

	ctx.Export(OpCreatedAt, created.CreatedAt)
	ctx.Export(OpUpdatedAt, created.UpdatedAt)
	ctx.Export(OpZoneId, created.ZoneId)

	return nil
}
