package module

import (
	"fmt"
	"strings"

	azurefunctionappflexconsumptionv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurefunctionappflexconsumption/v1alpha1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// storageContainerEndpoint is the deployment container's URL, joined from
// the account's own blob endpoint and the container's name (the container
// kind exports no URL: only the account knows its real endpoint). Mirrors
// the OpenTofu module's storage_container_endpoint local.
func storageContainerEndpoint(spec *azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionSpec) string {
	return blobEndpoint(spec) + "/" + spec.StorageContainerName.GetValue()
}

// blobEndpoint is the storage account's blob endpoint without its trailing
// slash.
func blobEndpoint(spec *azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionSpec) string {
	return strings.TrimSuffix(spec.StorageBlobEndpoint.GetValue(), "/")
}

// appSettingsMap builds the one map of settings App Service takes: the
// spec's settings, each by its source, then the Functions host's storage
// connection when the app reaches its storage by identity.
//
// A value_from_key_vault becomes an App Service Key Vault reference, which a
// Flex app resolves with its system-assigned identity; a secret_value is
// written as the setting's value, as a Pulumi secret, so it stays out of the
// plan and the state's plaintext; a value is written as is.
//
// With a connection string the provider writes AzureWebJobsStorage from the
// key; with an identity it writes nothing, so the host would have no storage
// and every trigger but HTTP would fail. The module writes the host's
// connection by identity, as Azure's portal does: the account's blob, queue
// and table services (the blob endpoint's host with its service swapped,
// which holds for partitioned-DNS and sovereign accounts too), the
// managed-identity credential, and the user-assigned identity when it is
// one. The provider reads these back as ordinary settings, so a refresh
// stays clean. Mirrors the OpenTofu module's merged_app_settings local.
func appSettingsMap(spec *azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionSpec) pulumi.StringMap {
	settings := pulumi.StringMap{}
	for _, setting := range spec.AppSettings {
		settings[setting.Name] = appSettingValue(setting)
	}
	if spec.StorageAuthenticationType == azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionStorageAuthenticationType_STORAGE_ACCOUNT_CONNECTION_STRING {
		return settings
	}
	blob := blobEndpoint(spec)
	settings["AzureWebJobsStorage__blobServiceUri"] = pulumi.String(blob)
	settings["AzureWebJobsStorage__queueServiceUri"] = pulumi.String(strings.Replace(blob, ".blob.", ".queue.", 1))
	settings["AzureWebJobsStorage__tableServiceUri"] = pulumi.String(strings.Replace(blob, ".blob.", ".table.", 1))
	settings["AzureWebJobsStorage__credential"] = pulumi.String("managedidentity")
	if spec.StorageAuthenticationType == azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionStorageAuthenticationType_USER_ASSIGNED_IDENTITY {
		settings["AzureWebJobsStorage__managedIdentityResourceId"] = pulumi.String(spec.StorageUserAssignedIdentityId.GetValue())
	}
	return settings
}

// appSettingValue is one setting's value, by its source.
func appSettingValue(setting *azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionSetting) pulumi.StringInput {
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

// readsKeyVault is whether any setting reads Key Vault.
func readsKeyVault(spec *azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionSpec) bool {
	for _, setting := range spec.AppSettings {
		if setting.ValueFromKeyVault != nil {
			return true
		}
	}
	return false
}

// identityType is the identity the app runs with. A Flex app reads every Key
// Vault reference with its system-assigned identity (the provider can't
// point the reads at another one), so a setting that reads Key Vault turns
// that identity on: no identity block becomes SystemAssigned, and
// UserAssigned gains it. The second result is false when the app has no
// identity. Mirrors the OpenTofu module's identity_type local.
func identityType(spec *azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionSpec) (azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionIdentityType, bool) {
	keyVault := readsKeyVault(spec)
	switch {
	case spec.Identity == nil && keyVault:
		return azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionIdentityType_SYSTEM_ASSIGNED, true
	case spec.Identity == nil:
		return 0, false
	case keyVault && spec.Identity.Type == azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionIdentityType_USER_ASSIGNED:
		return azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionIdentityType_SYSTEM_AND_USER_ASSIGNED, true
	default:
		return spec.Identity.Type, true
	}
}
