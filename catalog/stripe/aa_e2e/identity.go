package aa_e2e

import (
	"context"
	"os"
	"path/filepath"

	"github.com/pkg/errors"

	"github.com/plantonhq/planton/e2e/framework/provider"
)

// identityDeclared is the Stripe declared identity: a restricted key whose
// per-resource access is exactly the kind's iac/permissions.yaml. Stripe
// mints restricted keys only in its Dashboard, so the key is minted by hand
// once per kind, in test mode, and held in the vault
// (provider.VaultHeldCredential); the harness reads it, never mints.
const identityDeclared = "declared"

// ProvisionIdentity implements provider.IdentityProvisioner.
func (h *Harness) ProvisionIdentity(_ context.Context, tc *provider.KindTestContext, spec string) (string, func(), error) {
	if spec != identityDeclared {
		return "", nil, errors.Errorf("unknown Stripe identity %q (supported: %q)", spec, identityDeclared)
	}
	key, err := provider.VaultHeldCredential(tc.Kind)
	if err != nil {
		return "", nil, err
	}
	values := map[string]interface{}{"apiKey": key, "mode": "test"}
	if account := os.Getenv("STRIPE_ACCOUNT"); account != "" {
		values["stripeAccount"] = account
	}
	path, err := provider.WriteProviderConfig("stripe", values)
	if err != nil {
		return "", nil, err
	}
	return path, func() { os.RemoveAll(filepath.Dir(path)) }, nil
}
