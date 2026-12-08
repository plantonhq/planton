package module

import (
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/zerotrusttunnelcloudflaredvirtualnetwork"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// virtualNetwork provisions a Cloudflare Tunnel virtual network: an isolated routing
// segment that lets overlapping private CIDRs be reached through separate tunnels.
func virtualNetwork(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) error {
	spec := locals.CloudflareZeroTrustTunnelVirtualNetwork.Spec

	vnArgs := &zerotrusttunnelcloudflaredvirtualnetwork.ZeroTrustTunnelCloudflaredVirtualNetworkArgs{
		AccountId:        pulumi.String(spec.AccountId),
		Name:             pulumi.String(spec.Name),
		IsDefaultNetwork: pulumi.Bool(spec.GetIsDefaultNetwork()),
	}
	if spec.Comment != "" {
		vnArgs.Comment = pulumi.String(spec.Comment)
	}

	createdVirtualNetwork, err := zerotrusttunnelcloudflaredvirtualnetwork.NewZeroTrustTunnelCloudflaredVirtualNetwork(
		ctx,
		"virtual-network",
		vnArgs,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return errors.Wrap(err, "failed to create cloudflare tunnel virtual network")
	}

	ctx.Export(OpVirtualNetworkId, createdVirtualNetwork.ID())
	ctx.Export(OpVirtualNetworkName, createdVirtualNetwork.Name)

	return nil
}
