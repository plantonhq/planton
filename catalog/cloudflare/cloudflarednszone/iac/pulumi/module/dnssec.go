package module

import (
	"github.com/pkg/errors"
	cloudflarednszonev1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflarednszone/v1alpha1"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	cfzone "github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/zone"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/zonednssec"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// dnssec enables DNSSEC on the zone. The DS material Cloudflare computes is
// surfaced through the zone's outputs for entry at the registrar.
func dnssec(
	ctx *pulumi.Context,
	resourceName string,
	zone *cfzone.Zone,
	spec *cloudflarednszonev1alpha1.CloudflareDnsZoneDnssec,
	cloudflareProvider *cloudflaresdk.Provider,
) (*zonednssec.ZoneDnssec, error) {
	created, err := zonednssec.NewZoneDnssec(
		ctx,
		resourceName+"-dnssec",
		&zonednssec.ZoneDnssecArgs{
			ZoneId:            zone.ID(),
			Status:            pulumi.String("active"),
			DnssecMultiSigner: pulumi.Bool(spec.MultiSigner),
			DnssecPresigned:   pulumi.Bool(spec.Presigned),
			DnssecUseNsec3:    pulumi.Bool(spec.UseNsec3),
		},
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to enable dnssec")
	}
	return created, nil
}
