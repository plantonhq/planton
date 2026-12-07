package module

import (
	"regexp"
	"strings"
	"testing"

	azurecontainerappv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurecontainerapp/v1alpha1"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

// secretNamePattern is the spec's secret_name_format rule.
var secretNamePattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

// The naming law's fixed points, as literal names: the OpenTofu module
// (tf/locals.tf, env_var_secret_names) renders exactly these for the same
// pairs, so a change to either engine's rendering breaks this table first.
func TestEnvSecretName(t *testing.T) {
	cases := []struct {
		container, variable, want string
	}{
		{"api", "DATABASE_URL", "env-api-database-url-8a090999"},
		{"api", "database-url", "env-api-database-url-6822e9f3"},
		{"migrate", "DATABASE_URL", "env-migrate-database-url-52e5cb63"},
		{"web.v2", "A.B", "env-web-v2-a-b-7dc64594"},
		{"api", "_LEADING_", "env-api-leading-bcd26da1"},
	}
	for _, c := range cases {
		if got := envSecretName(c.container, c.variable); got != c.want {
			t.Errorf("envSecretName(%q, %q) = %q, want %q", c.container, c.variable, got, c.want)
		}
	}
}

func TestEnvSecretName_IsAlwaysAValidUniqueSecretName(t *testing.T) {
	long := strings.Repeat("VARIABLE_", 40)
	container := strings.Repeat("c", 46)
	names := map[string]string{}
	for _, pair := range [][2]string{
		{"api", "FOO_BAR"}, {"api", "foo_bar"}, {"api", "foo-bar"}, {"api", "FOO.BAR"},
		{"migrate", "FOO_BAR"}, {"api", "___"}, {container, long},
	} {
		name := envSecretName(pair[0], pair[1])
		if !secretNamePattern.MatchString(name) || len(name) > 253 {
			t.Errorf("envSecretName(%q, %q) = %q is not a valid Container Apps secret name", pair[0], pair[1], name)
		}
		if !strings.HasPrefix(name, "env-") {
			t.Errorf("envSecretName(%q, %q) = %q does not carry the reserved prefix", pair[0], pair[1], name)
		}
		if earlier, taken := names[name]; taken {
			t.Errorf("%q and %q/%q share the secret name %q", earlier, pair[0], pair[1], name)
		}
		names[name] = pair[0] + "/" + pair[1]
	}
}

func TestEnvVarSecrets_WritesOneSecretPerVariableSecret(t *testing.T) {
	spec := &azurecontainerappv1alpha1.AzureContainerAppSpec{
		Containers: []*azurecontainerappv1alpha1.AzureContainerAppContainer{{
			Name: "api",
			Env: []*azurecontainerappv1alpha1.AzureContainerAppEnvVar{
				{Name: "LOG_LEVEL", Value: "info"},
				{Name: "API_KEY", SecretValue: "s3cret"},
				{Name: "DB_PASSWORD", ValueFromKeyVault: &azurecontainerappv1alpha1.AzureContainerAppKeyVaultSecretSource{
					KeyVaultSecretId: "https://kv.vault.azure.net/secrets/db-password",
					Identity:         &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: "/subscriptions/s/resourceGroups/rg/providers/Microsoft.ManagedIdentity/userAssignedIdentities/id-api"}},
				}},
				{Name: "SHARED", SecretName: "authored"},
			},
		}},
		InitContainers: []*azurecontainerappv1alpha1.AzureContainerAppInitContainer{{
			Name: "migrate",
			Env:  []*azurecontainerappv1alpha1.AzureContainerAppEnvVar{{Name: "API_KEY", SecretValue: "s3cret"}},
		}},
	}
	if got := len(envVarSecrets(spec)); got != 3 {
		t.Fatalf("envVarSecrets wrote %d secrets, want 3 (two secret_value, one value_from_key_vault)", got)
	}
	if got := envVarSecretName("api", spec.Containers[0].Env[0]); got != "" {
		t.Errorf("a literal variable reads no secret, got %q", got)
	}
	if got := envVarSecretName("api", spec.Containers[0].Env[3]); got != "authored" {
		t.Errorf("an authored secret_name is kept, got %q", got)
	}
	if got, want := envVarSecretName("api", spec.Containers[0].Env[1]), envSecretName("api", "API_KEY"); got != want {
		t.Errorf("a secret_value reads its derived secret %q, got %q", want, got)
	}
}
