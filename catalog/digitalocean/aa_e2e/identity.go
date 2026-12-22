package aa_e2e

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/pkg/errors"

	"github.com/plantonhq/planton/e2e/framework/provider"
)

// identityDeclared is the DigitalOcean declared identity: a personal access
// token whose custom scopes are exactly the kind's iac/permissions.yaml.
// DigitalOcean mints custom-scope tokens only in its control panel, so the
// token is minted by hand once per kind and held in the vault
// (provider.VaultHeldCredential); the harness reads it, never mints.
//
// A kind whose module takes the Spaces key pair (a Spaces bucket is reached
// with that pair, not the token) also has the pair minted by hand, in the
// same vault item's spaces_access_id and spaces_secret_key fields.
const identityDeclared = "declared"

// The vault item fields holding the declared Spaces key pair.
const (
	spacesAccessIDField  = "spaces_access_id"
	spacesSecretKeyField = "spaces_secret_key"
)

// The vault reads, replaced in tests.
var (
	vaultCredential = provider.VaultHeldCredential
	vaultField      = provider.VaultHeldField
)

// ProvisionIdentity implements provider.IdentityProvisioner.
func (h *Harness) ProvisionIdentity(_ context.Context, tc *provider.KindTestContext, spec string) (string, func(), error) {
	if spec != identityDeclared {
		return "", nil, errors.Errorf("unknown DigitalOcean identity %q (supported: %q)", spec, identityDeclared)
	}
	region := os.Getenv("DIGITALOCEAN_DEFAULT_REGION")
	if region == "" {
		region = "nyc3"
	}
	config, err := declaredProviderConfig(tc.RepoRoot, tc.Kind, region)
	if err != nil {
		return "", nil, err
	}
	path, err := provider.WriteProviderConfig("digitalocean", config)
	if err != nil {
		return "", nil, err
	}
	return path, func() { os.RemoveAll(filepath.Dir(path)) }, nil
}

// declaredProviderConfig is the declared identity's DigitalOcean provider
// configuration, under the JSON names of DigitalOceanProviderConfig: the
// token, the region and, for a kind whose module takes them, the Spaces pair.
// The iac-input builder turns the pair into TF_VAR_spaces_access_id and
// TF_VAR_spaces_secret_key, which set the provider block's own arguments; the
// provider reads SPACES_ACCESS_KEY_ID and SPACES_SECRET_ACCESS_KEY from the
// environment only when those arguments are unset, so the lane never signs
// with the shell's pair.
func declaredProviderConfig(repoRoot, kind, region string) (map[string]interface{}, error) {
	takesSpaces, err := moduleTakesSpacesKeys(repoRoot, kind)
	if err != nil {
		return nil, err
	}
	token, err := vaultCredential(kind)
	if err != nil {
		return nil, err
	}
	config := map[string]interface{}{"apiToken": token, "defaultRegion": region}
	if !takesSpaces {
		return config, nil
	}
	accessID, err := vaultField(kind, spacesAccessIDField)
	if err != nil {
		return nil, err
	}
	secretKey, err := vaultField(kind, spacesSecretKeyField)
	if err != nil {
		return nil, err
	}
	config["spacesAccessId"] = accessID
	config["spacesSecretKey"] = secretKey
	return config, nil
}

// moduleTakesSpacesKeys reports whether the kind's OpenTofu provider block
// takes the Spaces key pair. A module that manages Spaces buckets without
// taking the pair is refused: its provider would sign with the pair in the
// shell's environment, and the lane would prove nothing about the declared
// identity.
func moduleTakesSpacesKeys(repoRoot, kind string) (bool, error) {
	dir := filepath.Join(repoRoot, "catalog", "digitalocean", kind, "iac", "tf")
	providerBlock, err := os.ReadFile(filepath.Join(dir, "provider.tf"))
	if err != nil && !os.IsNotExist(err) {
		return false, errors.Wrapf(err, "reading %s's OpenTofu provider block", kind)
	}
	if strings.Contains(string(providerBlock), spacesAccessIDField) {
		return true, nil
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.tf"))
	if err != nil {
		return false, err
	}
	for _, file := range files {
		body, err := os.ReadFile(file)
		if err != nil {
			return false, errors.Wrapf(err, "reading %s", file)
		}
		if strings.Contains(string(body), `"digitalocean_spaces_bucket`) {
			return false, errors.Errorf("%s's OpenTofu module manages Spaces buckets but its provider block does not take spaces_access_id and spaces_secret_key: the provider would sign with the shell's SPACES_ACCESS_KEY_ID, so the declared identity cannot be proven", kind)
		}
	}
	return false, nil
}
