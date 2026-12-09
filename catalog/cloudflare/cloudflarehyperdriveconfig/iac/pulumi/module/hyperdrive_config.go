package module

import (
	"encoding/json"

	"github.com/pkg/errors"
	cloudflarehyperdriveconfigv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflarehyperdriveconfig/v1alpha1"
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

	args := &hyperdriveconfig.HyperdriveConfigArgs{
		AccountId: pulumi.String(spec.AccountId),
		Name:      pulumi.String(spec.Name),
	}

	// The database is named by exactly one of origin (connection details) or
	// integration (a PlanetScale database whose credentials Cloudflare
	// provisions).
	if spec.Origin != nil {
		args.Origin = originArgs(spec.Origin)
	}
	if spec.Integration != nil {
		integration, err := integrationJSON(spec.Integration)
		if err != nil {
			return nil, err
		}
		// Create-only PlanetScale selection, sent as the provider's JSON
		// document; Cloudflare never returns it on read.
		args.Integration = pulumi.StringPtr(integration)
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

// originArgs maps the spec's origin connection details. Sensitive values
// arrive resolved (literal) via StringValueOrRef.GetValue().
func originArgs(origin *cloudflarehyperdriveconfigv1alpha1.CloudflareHyperdriveOrigin) *hyperdriveconfig.HyperdriveConfigOriginArgs {
	args := &hyperdriveconfig.HyperdriveConfigOriginArgs{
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
		args.Host = pulumi.StringPtr(origin.Host)
	}
	if origin.Port > 0 {
		args.Port = pulumi.IntPtr(int(origin.Port))
	}
	if origin.AccessClientId != "" {
		args.AccessClientId = pulumi.StringPtr(origin.AccessClientId)
	}
	if origin.AccessClientSecret != nil && origin.AccessClientSecret.GetValue() != "" {
		args.AccessClientSecret = pulumi.StringPtr(origin.AccessClientSecret.GetValue())
	}
	// Egress through a Workers VPC Service instead of dialing the public host.
	if origin.ServiceId != "" {
		args.ServiceId = pulumi.StringPtr(origin.ServiceId)
	}
	return args
}

// hyperdriveIntegration is the provider's integration JSON document. Keys
// follow the Cloudflare Hyperdrive API; custom_database_name is left out when
// unset so Cloudflare applies the engine default. The terraform module writes
// the same document with jsonencode.
type hyperdriveIntegration struct {
	Provider           string `json:"provider"`
	OrganizationName   string `json:"organization_name"`
	DatabaseName       string `json:"database_name"`
	DatabaseBranchName string `json:"database_branch_name"`
	Scheme             string `json:"scheme"`
	CustomDatabaseName string `json:"custom_database_name,omitempty"`
}

// integrationJSON serializes the spec's PlanetScale selection to the JSON
// document the provider takes.
func integrationJSON(in *cloudflarehyperdriveconfigv1alpha1.CloudflareHyperdriveIntegration) (string, error) {
	raw, err := json.Marshal(hyperdriveIntegration{
		Provider:           in.Provider.String(),
		OrganizationName:   in.OrganizationName,
		DatabaseName:       in.DatabaseName,
		DatabaseBranchName: in.DatabaseBranchName,
		Scheme:             in.Scheme.String(),
		CustomDatabaseName: in.CustomDatabaseName,
	})
	if err != nil {
		return "", errors.Wrap(err, "failed to serialize the hyperdrive integration")
	}
	return string(raw), nil
}
