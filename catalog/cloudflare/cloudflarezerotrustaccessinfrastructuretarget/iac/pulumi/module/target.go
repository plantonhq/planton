package module

import (
	"github.com/pkg/errors"
	cloudflarezerotrustaccessinfrastructuretargetv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflarezerotrustaccessinfrastructuretarget/v1alpha1"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/zerotrustaccessinfrastructuretarget"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// target registers the infrastructure target: the hostname/IP inventory row
// that Access infrastructure applications select and broker SSH access to.
// A plain CRUD resource: real create, in-place updates (hostname, addresses,
// virtual networks), real delete. Only the account forces replacement.
func target(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) error {
	spec := locals.CloudflareZeroTrustAccessInfrastructureTarget.Spec

	args := &zerotrustaccessinfrastructuretarget.ZeroTrustAccessInfrastructureTargetArgs{
		AccountId: pulumi.String(spec.AccountId),
		Hostname:  pulumi.String(spec.Hostname),
		Ip:        buildIp(spec.Ip),
	}

	// Tags are optional and computed: left unset, Cloudflare keeps the
	// target's live tags, so an empty map is never sent and never clears them.
	if len(spec.Tags) > 0 {
		args.Tags = pulumi.ToStringMap(spec.Tags)
	}

	createdTarget, err := zerotrustaccessinfrastructuretarget.NewZeroTrustAccessInfrastructureTarget(
		ctx,
		"target",
		args,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return errors.Wrap(err, "failed to create infrastructure target")
	}

	ctx.Export(OpTargetId, createdTarget.ID())

	return nil
}

// buildIp maps the spec's per-family address blocks. An omitted
// virtual_network_id is not sent -- Cloudflare then assigns the account's
// default virtual network (the field is computed on the provider side, so
// the assigned value never drifts).
func buildIp(ip *cloudflarezerotrustaccessinfrastructuretargetv1alpha1.CloudflareZeroTrustAccessInfrastructureTargetIp) zerotrustaccessinfrastructuretarget.ZeroTrustAccessInfrastructureTargetIpArgs {
	ipArgs := zerotrustaccessinfrastructuretarget.ZeroTrustAccessInfrastructureTargetIpArgs{}

	if ip.Ipv4 != nil {
		ipv4 := zerotrustaccessinfrastructuretarget.ZeroTrustAccessInfrastructureTargetIpIpv4Args{
			IpAddr: pulumi.String(ip.Ipv4.IpAddr),
		}
		if ip.Ipv4.VirtualNetworkId.GetValue() != "" {
			ipv4.VirtualNetworkId = pulumi.String(ip.Ipv4.VirtualNetworkId.GetValue())
		}
		ipArgs.Ipv4 = ipv4
	}

	if ip.Ipv6 != nil {
		ipv6 := zerotrustaccessinfrastructuretarget.ZeroTrustAccessInfrastructureTargetIpIpv6Args{
			IpAddr: pulumi.String(ip.Ipv6.IpAddr),
		}
		if ip.Ipv6.VirtualNetworkId.GetValue() != "" {
			ipv6.VirtualNetworkId = pulumi.String(ip.Ipv6.VirtualNetworkId.GetValue())
		}
		ipArgs.Ipv6 = ipv6
	}

	return ipArgs
}
