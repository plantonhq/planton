package module

import (
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/hyperdriveconfig"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// hyperdriveConfig provisions the Cloudflare Hyperdrive config and exports its outputs.
func hyperdriveConfig(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) (*hyperdriveconfig.HyperdriveConfig, error) {
	spec := locals.CloudflareHyperdriveConfig.Spec
	origin := spec.Origin

	// Sensitive values arrive resolved (literal) via StringValueOrRef.GetValue().
	originArgs := &hyperdriveconfig.HyperdriveConfigOriginArgs{
		Database: pulumi.String(origin.Database),
		Scheme:   pulumi.String(origin.Scheme.String()),
		User:     pulumi.String(origin.User),
		Password: pulumi.String(origin.Password.GetValue()),
	}
	// host is optional (a VPC-service origin omits it): guard like the other
	// optional origin fields so an unset host is OMITTED, never sent as "" --
	// the terraform module omits it too, and an unconditional empty string is
	// the cross-engine divergence class caught live on the worker module.
	if origin.Host != "" {
		originArgs.Host = pulumi.StringPtr(origin.Host)
	}
	if origin.Port > 0 {
		originArgs.Port = pulumi.IntPtr(int(origin.Port))
	}
	if origin.AccessClientId != "" {
		originArgs.AccessClientId = pulumi.StringPtr(origin.AccessClientId)
	}
	if origin.AccessClientSecret != nil && origin.AccessClientSecret.GetValue() != "" {
		originArgs.AccessClientSecret = pulumi.StringPtr(origin.AccessClientSecret.GetValue())
	}
	// Egress through a Workers VPC Service instead of dialing the public host.
	if origin.ServiceId != "" {
		originArgs.ServiceId = pulumi.StringPtr(origin.ServiceId)
	}

	args := &hyperdriveconfig.HyperdriveConfigArgs{
		AccountId: pulumi.String(spec.AccountId),
		Name:      pulumi.String(spec.Name),
		Origin:    originArgs,
	}

	if c := spec.Caching; c != nil {
		cachingArgs := &hyperdriveconfig.HyperdriveConfigCachingArgs{
			Disabled: pulumi.BoolPtr(c.Disabled),
		}
		if c.MaxAge > 0 {
			cachingArgs.MaxAge = pulumi.IntPtr(int(c.MaxAge))
		}
		if c.StaleWhileRevalidate > 0 {
			cachingArgs.StaleWhileRevalidate = pulumi.IntPtr(int(c.StaleWhileRevalidate))
		}
		args.Caching = cachingArgs
	}

	if m := spec.Mtls; m != nil && (m.CaCertificateId != "" || m.MtlsCertificateId != "" || m.Sslmode != "") {
		mtlsArgs := &hyperdriveconfig.HyperdriveConfigMtlsArgs{}
		if m.CaCertificateId != "" {
			mtlsArgs.CaCertificateId = pulumi.StringPtr(m.CaCertificateId)
		}
		if m.MtlsCertificateId != "" {
			mtlsArgs.MtlsCertificateId = pulumi.StringPtr(m.MtlsCertificateId)
		}
		if m.Sslmode != "" {
			mtlsArgs.Sslmode = pulumi.StringPtr(m.Sslmode)
		}
		args.Mtls = mtlsArgs
	}

	if spec.OriginConnectionLimit > 0 {
		args.OriginConnectionLimit = pulumi.IntPtr(int(spec.OriginConnectionLimit))
	}

	created, err := hyperdriveconfig.NewHyperdriveConfig(
		ctx,
		"hyperdrive-config",
		args,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create cloudflare hyperdrive config")
	}

	ctx.Export(OpHyperdriveId, created.ID())
	ctx.Export(OpName, created.Name)

	return created, nil
}
