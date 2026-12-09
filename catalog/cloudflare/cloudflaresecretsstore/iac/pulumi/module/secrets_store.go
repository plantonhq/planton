package module

import (
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/secretsstore"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// secretsStore creates the account-level Secrets Store. Every argument is
// create-only (the provider's Update is an empty stub and every field forces
// replacement). Cloudflare refuses to delete a store that still holds
// secrets unless force is in effect, so a destroy or a replacement of a
// non-empty store fails without it and cascade-deletes its secrets with it.
// Cloudflare also allows only one store per account: if one already exists
// (e.g. dashboard-created), this create fails and the existing store should
// be adopted by import instead.
func secretsStore(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) error {
	spec := locals.CloudflareSecretsStore.Spec

	args := &secretsstore.SecretsStoreArgs{
		AccountId: pulumi.String(spec.AccountId),
		Name:      pulumi.String(spec.Name),
	}
	// Delete-time query parameter, never returned by Cloudflare; sent only
	// when set (unset keeps the provider default, false).
	if spec.Force != nil {
		args.Force = pulumi.BoolPtr(spec.GetForce())
	}

	createdStore, err := secretsstore.NewSecretsStore(
		ctx,
		"secrets_store",
		args,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return errors.Wrap(err, "failed to create secrets store")
	}

	ctx.Export(OpStoreId, createdStore.ID())

	return nil
}
