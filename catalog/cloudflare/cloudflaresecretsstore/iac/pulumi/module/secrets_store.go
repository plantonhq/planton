package module

import (
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/secretsstore"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// secretsStore creates the account-level Secrets Store. Both arguments are
// create-only at the API (the provider's Update is an empty stub and every
// field forces replacement) -- a name change replaces the store AND every
// secret inside it. Cloudflare also allows only one store per account: if
// one already exists (e.g. dashboard-created), this create fails and the
// existing store should be adopted by import instead.
func secretsStore(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) error {
	spec := locals.CloudflareSecretsStore.Spec

	createdStore, err := secretsstore.NewSecretsStore(
		ctx,
		"secrets_store",
		&secretsstore.SecretsStoreArgs{
			AccountId: pulumi.String(spec.AccountId),
			Name:      pulumi.String(spec.Name),
		},
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return errors.Wrap(err, "failed to create secrets store")
	}

	ctx.Export(OpStoreId, createdStore.ID())

	return nil
}
