package aa_e2e

import (
	"context"
	"os"
	"path/filepath"

	"github.com/pkg/errors"

	"github.com/plantonhq/planton/e2e/framework/provider"
)

// identityDeclared is the DigitalOcean declared identity: a personal access
// token whose custom scopes are exactly the kind's iac/permissions.yaml.
// DigitalOcean mints custom-scope tokens only in its control panel, so the
// token is minted by hand once per kind and held in the vault
// (provider.VaultHeldCredential); the harness reads it, never mints.
const identityDeclared = "declared"

// ProvisionIdentity implements provider.IdentityProvisioner.
func (h *Harness) ProvisionIdentity(_ context.Context, tc *provider.KindTestContext, spec string) (string, func(), error) {
	if spec != identityDeclared {
		return "", nil, errors.Errorf("unknown DigitalOcean identity %q (supported: %q)", spec, identityDeclared)
	}
	token, err := provider.VaultHeldCredential(tc.Kind)
	if err != nil {
		return "", nil, err
	}
	region := os.Getenv("DIGITALOCEAN_DEFAULT_REGION")
	if region == "" {
		region = "nyc3"
	}
	path, err := provider.WriteProviderConfig("digitalocean", map[string]interface{}{"apiToken": token, "defaultRegion": region})
	if err != nil {
		return "", nil, err
	}
	return path, func() { os.RemoveAll(filepath.Dir(path)) }, nil
}
