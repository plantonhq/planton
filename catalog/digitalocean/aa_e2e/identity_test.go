package aa_e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pkg/errors"
)

// fakeVault replaces the vault reads with fields held in memory.
func fakeVault(t *testing.T, fields map[string]string) {
	t.Helper()
	read := func(kind, field string) (string, error) {
		if value, ok := fields[field]; ok {
			return value, nil
		}
		return "", errors.Errorf("no field %s in the vault item for %s", field, kind)
	}
	oldCredential, oldField := vaultCredential, vaultField
	vaultCredential = func(kind string) (string, error) { return read(kind, "credential") }
	vaultField = read
	t.Cleanup(func() { vaultCredential, vaultField = oldCredential, oldField })
}

// writeModule writes a kind's OpenTofu files under a fake repository root.
func writeModule(t *testing.T, kind string, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "catalog", "digitalocean", kind, "iac", "tf")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

const spacesProviderBlock = `provider "digitalocean" {
  token             = var.digitalocean_token
  spaces_access_id  = var.spaces_access_id
  spaces_secret_key = var.spaces_secret_key
}`

const tokenProviderBlock = `provider "digitalocean" {
  token = var.digitalocean_token
}`

func TestDeclaredProviderConfigCarriesTheSpacesPairForASpacesKind(t *testing.T) {
	fakeVault(t, map[string]string{"credential": "tok", "spaces_access_id": "AKID", "spaces_secret_key": "SECRET"})
	root := writeModule(t, "digitaloceanbucket", map[string]string{
		"provider.tf": spacesProviderBlock,
		"main.tf":     `resource "digitalocean_spaces_bucket" "main" {}`,
	})
	config, err := declaredProviderConfig(root, "digitaloceanbucket", "nyc3")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]interface{}{"apiToken": "tok", "defaultRegion": "nyc3", "spacesAccessId": "AKID", "spacesSecretKey": "SECRET"}
	if len(config) != len(want) {
		t.Fatalf("config = %v, want %v", config, want)
	}
	for key, value := range want {
		if config[key] != value {
			t.Errorf("config[%s] = %v, want %v", key, config[key], value)
		}
	}
}

func TestDeclaredProviderConfigCarriesNoSpacesPairForATokenKind(t *testing.T) {
	fakeVault(t, map[string]string{"credential": "tok", "spaces_access_id": "AKID", "spaces_secret_key": "SECRET"})
	root := writeModule(t, "digitaloceanvpc", map[string]string{
		"provider.tf": tokenProviderBlock,
		"main.tf":     `resource "digitalocean_vpc" "main" {}`,
	})
	config, err := declaredProviderConfig(root, "digitaloceanvpc", "nyc3")
	if err != nil {
		t.Fatal(err)
	}
	if len(config) != 2 || config["apiToken"] != "tok" || config["defaultRegion"] != "nyc3" {
		t.Fatalf("config = %v, want only apiToken and defaultRegion", config)
	}
}

func TestDeclaredProviderConfigFailsOnAMissingSpacesField(t *testing.T) {
	fakeVault(t, map[string]string{"credential": "tok", "spaces_access_id": "AKID"})
	root := writeModule(t, "digitaloceanbucket", map[string]string{"provider.tf": spacesProviderBlock})
	_, err := declaredProviderConfig(root, "digitaloceanbucket", "nyc3")
	if err == nil || !strings.Contains(err.Error(), "spaces_secret_key") {
		t.Fatalf("err = %v, want one naming spaces_secret_key", err)
	}
}

func TestDeclaredProviderConfigRefusesAModuleThatWouldSignWithTheShellsPair(t *testing.T) {
	fakeVault(t, map[string]string{"credential": "tok"})
	root := writeModule(t, "digitaloceanexample", map[string]string{
		"provider.tf": tokenProviderBlock,
		"main.tf":     `resource "digitalocean_spaces_bucket_object" "o" {}`,
	})
	_, err := declaredProviderConfig(root, "digitaloceanexample", "nyc3")
	if err == nil || !strings.Contains(err.Error(), "SPACES_ACCESS_KEY_ID") {
		t.Fatalf("err = %v, want a refusal naming the shell's pair", err)
	}
}

// Every DigitalOcean kind in the repository either takes the Spaces pair or
// manages no Spaces bucket, so no declared lane is refused today.
func TestEveryDigitalOceanKindIsReadable(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	kinds, err := filepath.Glob(filepath.Join(root, "catalog", "digitalocean", "digitalocean*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(kinds) == 0 {
		t.Skip("the catalog is not beside the test (a sandboxed build)")
	}
	for _, dir := range kinds {
		kind := filepath.Base(dir)
		takesSpaces, err := moduleTakesSpacesKeys(root, kind)
		if err != nil {
			t.Errorf("%s: %v", kind, err)
		}
		if takesSpaces != (kind == "digitaloceanbucket") {
			t.Errorf("%s: takes the Spaces pair = %v", kind, takesSpaces)
		}
	}
}
