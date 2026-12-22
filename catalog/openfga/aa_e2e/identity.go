package aa_e2e

import (
	"context"
	"os"
	"path/filepath"

	"github.com/pkg/errors"

	"github.com/plantonhq/planton/e2e/framework/provider"
)

// identityDeclared is the OpenFGA declared identity: the server's pre-shared key. OpenFGA's keys
// carry no scopes -- a valid key grants the whole API, which is what every kind's
// iac/permissions.yaml declares -- so the lane's credential is exactly the harness's key, written
// as the provider configuration a console deploy would bind.
const identityDeclared = "declared"

// ProvisionIdentity implements provider.IdentityProvisioner.
func (h *Harness) ProvisionIdentity(_ context.Context, _ *provider.KindTestContext, spec string) (string, func(), error) {
	if spec != identityDeclared {
		return "", nil, errors.Errorf("unknown OpenFGA identity %q (supported: %q)", spec, identityDeclared)
	}
	if h.apiURL == "" || h.key == "" {
		return "", nil, errors.New("the OpenFGA server is not running: Setup must succeed before a lane's identity is provisioned")
	}
	path, err := provider.WriteProviderConfig("openfga", map[string]interface{}{"apiUrl": h.apiURL, "apiToken": h.key})
	if err != nil {
		return "", nil, err
	}
	return path, func() { os.RemoveAll(filepath.Dir(path)) }, nil
}

// CleanLaneIdentities has nothing to remove: the key lives only as long as the test process's
// server, and no lane mints anything of its own.
func (h *Harness) CleanLaneIdentities(_ context.Context) error {
	return nil
}

// HeldPermissionRefused implements provider.GrantPropagationJudge. The key is valid the moment
// the server starts, so no refusal is ever a grant still on its way.
func (h *Harness) HeldPermissionRefused(_ *provider.KindTestContext, _ error) (string, bool) {
	return "", false
}
