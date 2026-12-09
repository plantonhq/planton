package module

import (
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/workerskvnamespace"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// kvNamespace provisions the Workers KV namespace and exports its outputs.
func kvNamespace(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) (*workerskvnamespace.WorkersKvNamespace, error) {

	// Build the namespace arguments directly from proto fields. Entries are
	// seeded as CloudflareWorkersKvPair resources or written by the Worker at
	// runtime.
	spec := locals.CloudflareKvNamespace.Spec
	kvArgs := &workerskvnamespace.WorkersKvNamespaceArgs{
		AccountId: pulumi.String(spec.AccountId),
		Title:     pulumi.String(spec.NamespaceName),
	}

	// Jurisdiction and mode are create-time choices (the provider replaces the
	// namespace when either changes); empty means unset and is not sent.
	if spec.Jurisdiction != "" {
		kvArgs.Jurisdiction = pulumi.String(spec.Jurisdiction)
	}
	if spec.Mode != "" {
		kvArgs.Mode = pulumi.String(spec.Mode)
	}

	// Create the namespace.
	createdKvNamespace, err := workerskvnamespace.NewWorkersKvNamespace(
		ctx,
		"kv_namespace",
		kvArgs,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create workers kv namespace")
	}

	// Export the namespace ID and URL-encoding support as outputs.
	ctx.Export(OpNamespaceId, createdKvNamespace.ID())
	ctx.Export(OpSupportsUrlEncoding, createdKvNamespace.SupportsUrlEncoding)

	return createdKvNamespace, nil
}
