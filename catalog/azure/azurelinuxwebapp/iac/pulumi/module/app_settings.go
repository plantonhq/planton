package module

import (
	"fmt"

	azurelinuxwebappv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurelinuxwebapp/v1alpha1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// appSettingsMap builds the one map of settings App Service takes from the
// spec's settings, each by its source: a value_from_key_vault becomes an App
// Service Key Vault reference, which App Service resolves with the app's
// key_vault_reference_identity_id; a secret_value is written as the setting's
// value, as a Pulumi secret, so it stays out of the plan and the state's
// plaintext; a value is written as is. The Application Insights connection
// string, when set, joins as APPLICATIONINSIGHTS_CONNECTION_STRING -- the form
// the App Service agent discovers its telemetry destination by.
func appSettingsMap(spec *azurelinuxwebappv1alpha1.AzureLinuxWebAppSpec) pulumi.StringMap {
	settings := pulumi.StringMap{}
	for _, setting := range spec.AppSettings {
		settings[setting.Name] = appSettingValue(setting)
	}
	if spec.ApplicationInsightsConnectionString != nil {
		settings["APPLICATIONINSIGHTS_CONNECTION_STRING"] = pulumi.String(spec.ApplicationInsightsConnectionString.GetValue())
	}
	return settings
}

// appSettingValue is one setting's value, by its source.
func appSettingValue(setting *azurelinuxwebappv1alpha1.AzureLinuxWebAppSetting) pulumi.StringInput {
	switch {
	case setting.ValueFromKeyVault != nil:
		return pulumi.String(keyVaultReference(setting.ValueFromKeyVault.KeyVaultSecretId))
	case setting.SecretValue != "":
		return pulumi.ToSecret(pulumi.String(setting.SecretValue)).(pulumi.StringOutput)
	default:
		return pulumi.String(setting.Value)
	}
}

// keyVaultReference spells an App Service Key Vault reference to a secret URI.
func keyVaultReference(secretURI string) string {
	return fmt.Sprintf("@Microsoft.KeyVault(SecretUri=%s)", secretURI)
}
