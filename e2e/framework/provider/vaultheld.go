package provider

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/pkg/errors"
)

// VaultHeldItemPrefix names the vault items that hold a kind's declared
// credential where the provider mints least-privilege credentials only in its
// own dashboard (DigitalOcean's custom-scope tokens, Stripe's restricted
// keys): planton.e2e.declared.<kind>, in the planton vault, its secret in the
// item's "credential" field. A person (or an agent in their browser) mints it
// with exactly the kind's iac/permissions.yaml before the kind's proving run.
const VaultHeldItemPrefix = "planton.e2e.declared."

// VaultHeldCredential reads a kind's declared credential from the vault with
// the 1Password CLI. An unattended run reads it with OP_SERVICE_ACCOUNT_TOKEN.
// A missing item refuses in words naming the item to mint.
func VaultHeldCredential(kind string) (string, error) {
	item := VaultHeldItemPrefix + kind
	cmd := exec.Command("op", "read", "-n", "op://planton/"+item+"/credential")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", errors.Errorf("this kind proves with a credential minted by hand, held in the vault item %s (field credential): mint one holding exactly the kind's iac/permissions.yaml and store it there (op answered: %s)",
			item, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

// VaultHeldField reads another field of a kind's vault item, for a credential
// that comes in parts (DigitalOcean's Spaces key pair beside the API token).
// A missing or empty field refuses in words naming the item and the field.
func VaultHeldField(kind, field string) (string, error) {
	item := VaultHeldItemPrefix + kind
	cmd := exec.Command("op", "read", "-n", "op://planton/"+item+"/"+field)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", errors.Errorf("this kind proves with a credential minted by hand, held in the vault item %s (field %s): store it there (op answered: %s)",
			item, field, strings.TrimSpace(stderr.String()))
	}
	value := strings.TrimSpace(string(out))
	if value == "" {
		return "", errors.Errorf("the vault item %s holds an empty field %s: store the value there", item, field)
	}
	return value, nil
}

// WriteProviderConfig writes a lane identity's provider configuration as the
// iac-input builder reads it (JSON is YAML) and returns its path; the caller
// removes its directory after the lane.
func WriteProviderConfig(prefix string, values map[string]interface{}) (string, error) {
	dir, err := os.MkdirTemp("", "planton-e2e-"+prefix+"-identity-")
	if err != nil {
		return "", errors.Wrap(err, "creating a directory for the lane identity's provider configuration")
	}
	body, err := json.Marshal(values)
	if err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	path := filepath.Join(dir, "provider-config.yaml")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		os.RemoveAll(dir)
		return "", errors.Wrap(err, "writing the lane identity's provider configuration")
	}
	return path, nil
}
