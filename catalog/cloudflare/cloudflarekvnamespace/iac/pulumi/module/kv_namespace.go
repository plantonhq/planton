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

	// Build the namespace arguments directly from proto fields.
	// A KV namespace carries only an account and a title; entries are seeded as
	// CloudflareWorkersKvPair resources or written by the Worker at runtime.
	kvArgs := &workerskvnamespace.WorkersKvNamespaceArgs{
		AccountId: pulumi.String(locals.CloudflareKvNamespace.Spec.AccountId),
		Title:     pulumi.String(locals.CloudflareKvNamespace.Spec.NamespaceName),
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
