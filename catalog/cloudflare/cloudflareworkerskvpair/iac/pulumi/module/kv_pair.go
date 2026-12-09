package module

import (
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/workerskv"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// kvPair writes a single key-value entry into the target KV namespace.
func kvPair(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) (*workerskv.WorkersKv, error) {
	spec := locals.CloudflareWorkersKvPair.Spec

	namespaceId := ""
	if spec.NamespaceId != nil {
		namespaceId = spec.NamespaceId.GetValue()
	}

	args := &workerskv.WorkersKvArgs{
		AccountId:   pulumi.String(spec.AccountId),
		NamespaceId: pulumi.String(namespaceId),
		KeyName:     pulumi.String(spec.KeyName),
		Value:       pulumi.String(spec.Value),
	}
	if spec.Metadata != "" {
		args.Metadata = pulumi.StringPtr(spec.Metadata)
	}
	// Expiry is sent only when set. Cloudflare never returns it on read: an
	// expired entry reads as gone on a refresh, and the next update writes it
	// again.
	if spec.Expiration != nil {
		args.Expiration = pulumi.Float64Ptr(float64(spec.GetExpiration()))
	}
	if spec.ExpirationTtl != nil {
		args.ExpirationTtl = pulumi.Float64Ptr(float64(spec.GetExpirationTtl()))
	}

	created, err := workerskv.NewWorkersKv(
		ctx,
		"kv-pair",
		args,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create cloudflare workers kv pair")
	}

	ctx.Export(OpKeyName, pulumi.String(spec.KeyName))
	ctx.Export(OpNamespaceId, pulumi.String(namespaceId))

	return created, nil
}
