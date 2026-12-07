package module

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"

	azurecontainerappv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurecontainerapp/v1alpha1"
	"github.com/pulumi/pulumi-azure/sdk/v6/go/azure/containerapp"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// A variable's own secret -- its secret_value, or the Key Vault secret its
// value_from_key_vault names -- is written as one of the app's secrets,
// because a Container App's variables reach a secret only through the app's
// secrets list. The module writes that entry itself, so the author keeps the
// secret on the variable that uses it, and points the variable at it by name.
//
// The naming law, shared with the OpenTofu module (tf/locals.tf):
//
//	env-<container>-<variable>-<hash>
//
// <container> is the container's name (already lowercase letters, digits,
// dots and hyphens; dots become hyphens), <variable> the variable's name
// lowercased with every run of other characters made one hyphen and capped
// at envSecretVariableMaxLen, and <hash> the first 8 hex digits of the
// SHA-256 of "<container>/<variable>" over the exact, unfolded names. The
// hash keeps FOO_BAR and foo-bar, or one variable in an init container and a
// main container, from ever sharing a secret; the prefix is reserved (the
// spec refuses an authored secret named env-...), so an authored secret
// never takes one either. The longest name is 4+46+1+190+1+8 = 250
// characters, inside Container Apps' 253.

// envSecretVariableMaxLen caps the variable's part of a derived name.
const envSecretVariableMaxLen = 190

var envSecretUnsafe = regexp.MustCompile(`[^a-z0-9]+`)

// envSecretName renders the name of the app secret that holds one
// variable's secret.
func envSecretName(container, variable string) string {
	sum := sha256.Sum256([]byte(container + "/" + variable))
	return "env-" + envSecretSlug(container, len(container)) + "-" +
		envSecretSlug(variable, envSecretVariableMaxLen) + "-" + hex.EncodeToString(sum[:])[:8]
}

// envSecretSlug folds a name into the characters a secret name allows.
func envSecretSlug(name string, maxLen int) string {
	slug := strings.Trim(envSecretUnsafe.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if len(slug) > maxLen {
		slug = strings.TrimRight(slug[:maxLen], "-")
	}
	return slug
}

// envVarSecrets returns the app secrets the containers' and init
// containers' variables need written, in spec order.
func envVarSecrets(spec *azurecontainerappv1alpha1.AzureContainerAppSpec) containerapp.AppSecretArray {
	var secrets containerapp.AppSecretArray
	add := func(container string, env []*azurecontainerappv1alpha1.AzureContainerAppEnvVar) {
		for _, e := range env {
			if secret, ok := envVarSecret(container, e); ok {
				secrets = append(secrets, secret)
			}
		}
	}
	for _, c := range spec.Containers {
		add(c.Name, c.Env)
	}
	for _, ic := range spec.InitContainers {
		add(ic.Name, ic.Env)
	}
	return secrets
}

// envVarSecret is the app secret one variable needs, when it carries a
// secret_value or a value_from_key_vault.
func envVarSecret(container string, e *azurecontainerappv1alpha1.AzureContainerAppEnvVar) (containerapp.AppSecretArgs, bool) {
	name := pulumi.String(envSecretName(container, e.Name))
	switch {
	case e.ValueFromKeyVault != nil:
		return containerapp.AppSecretArgs{
			Name:             name,
			KeyVaultSecretId: pulumi.StringPtr(e.ValueFromKeyVault.KeyVaultSecretId),
			Identity:         pulumi.StringPtr(e.ValueFromKeyVault.GetIdentity().GetValue()),
		}, true
	case e.SecretValue != "":
		return containerapp.AppSecretArgs{
			Name:  name,
			Value: pulumi.StringPtr(e.SecretValue),
		}, true
	}
	return containerapp.AppSecretArgs{}, false
}

// envVarSecretName is the app secret a variable reads, if any: its authored
// secret_name, or the derived name of its own secret.
func envVarSecretName(container string, e *azurecontainerappv1alpha1.AzureContainerAppEnvVar) string {
	switch {
	case e.SecretName != "":
		return e.SecretName
	case e.ValueFromKeyVault != nil || e.SecretValue != "":
		return envSecretName(container, e.Name)
	}
	return ""
}
