package module

import (
	"testing"

	azurefunctionappflexconsumptionv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurefunctionappflexconsumption/v1alpha1"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type flexSpec = azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionSpec

const (
	connectionString = azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionStorageAuthenticationType_STORAGE_ACCOUNT_CONNECTION_STRING
	systemAssigned   = azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionStorageAuthenticationType_SYSTEM_ASSIGNED_IDENTITY
	userAssigned     = azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionStorageAuthenticationType_USER_ASSIGNED_IDENTITY
	identityId       = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/app-rg/providers/Microsoft.ManagedIdentity/userAssignedIdentities/app-mi"
)

func literal(value string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: value}}
}

func storageSpec(auth azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionStorageAuthenticationType, endpoint string) *flexSpec {
	return &flexSpec{
		StorageBlobEndpoint:           literal(endpoint),
		StorageContainerName:          literal("deployments"),
		StorageAuthenticationType:     auth,
		StorageUserAssignedIdentityId: literal(identityId),
	}
}

// plain reads a setting the module wrote as a plain string.
func plain(t *testing.T, settings pulumi.StringMap, name string) string {
	t.Helper()
	value, ok := settings[name].(pulumi.String)
	if !ok {
		t.Fatalf("setting %s is %T, not a plain string", name, settings[name])
	}
	return string(value)
}

func TestTheContainerEndpointJoinsTheAccountsBlobEndpointAndTheContainer(t *testing.T) {
	for _, endpoint := range []string{"https://appstorage.blob.core.windows.net/", "https://appstorage.blob.core.windows.net"} {
		got := storageContainerEndpoint(storageSpec(connectionString, endpoint))
		if got != "https://appstorage.blob.core.windows.net/deployments" {
			t.Errorf("from %q got %q", endpoint, got)
		}
	}
}

func TestAConnectionStringLeavesHostStorageToAzure(t *testing.T) {
	settings := appSettingsMap(storageSpec(connectionString, "https://appstorage.blob.core.windows.net/"))
	if len(settings) != 0 {
		t.Errorf("connection-string mode wrote %d settings; the provider writes AzureWebJobsStorage itself", len(settings))
	}
}

func TestAnIdentityWritesTheHostsStorageConnection(t *testing.T) {
	settings := appSettingsMap(storageSpec(userAssigned, "https://appstorage.z12.blob.storage.azure.net/"))
	want := map[string]string{
		"AzureWebJobsStorage__blobServiceUri":            "https://appstorage.z12.blob.storage.azure.net",
		"AzureWebJobsStorage__queueServiceUri":           "https://appstorage.z12.queue.storage.azure.net",
		"AzureWebJobsStorage__tableServiceUri":           "https://appstorage.z12.table.storage.azure.net",
		"AzureWebJobsStorage__credential":                "managedidentity",
		"AzureWebJobsStorage__managedIdentityResourceId": identityId,
	}
	if len(settings) != len(want) {
		t.Fatalf("wrote %d settings, want %d", len(settings), len(want))
	}
	for name, value := range want {
		if got := plain(t, settings, name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}

	settings = appSettingsMap(storageSpec(systemAssigned, "https://appstorage.blob.core.windows.net/"))
	if _, named := settings["AzureWebJobsStorage__managedIdentityResourceId"]; named {
		t.Errorf("a system-assigned identity named a user-assigned identity for host storage")
	}
	if got := plain(t, settings, "AzureWebJobsStorage__queueServiceUri"); got != "https://appstorage.queue.core.windows.net" {
		t.Errorf("queue service = %q", got)
	}
}

func TestEachSettingIsWrittenByItsSource(t *testing.T) {
	spec := storageSpec(connectionString, "https://appstorage.blob.core.windows.net/")
	spec.AppSettings = []*azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionSetting{
		{Name: "REGION", Value: "eastus"},
		{Name: "DB_PASSWORD", ValueFromKeyVault: &azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionKeyVaultReference{
			KeyVaultSecretId: "https://acme-kv.vault.azure.net/secrets/db-password",
		}},
		{Name: "API_TOKEN", SecretValue: "hunter2"},
	}
	settings := appSettingsMap(spec)
	if got := plain(t, settings, "REGION"); got != "eastus" {
		t.Errorf("REGION = %q", got)
	}
	if got := plain(t, settings, "DB_PASSWORD"); got != "@Microsoft.KeyVault(SecretUri=https://acme-kv.vault.azure.net/secrets/db-password)" {
		t.Errorf("DB_PASSWORD = %q", got)
	}
	if _, isPlain := settings["API_TOKEN"].(pulumi.String); isPlain {
		t.Errorf("API_TOKEN, a secret_value, was written as a plain string instead of a Pulumi secret")
	}
}

func TestAKeyVaultSettingTurnsOnTheSystemAssignedIdentity(t *testing.T) {
	const (
		system     = azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionIdentityType_SYSTEM_ASSIGNED
		user       = azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionIdentityType_USER_ASSIGNED
		systemUser = azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionIdentityType_SYSTEM_AND_USER_ASSIGNED
	)
	keyVault := []*azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionSetting{{
		Name:              "DB_PASSWORD",
		ValueFromKeyVault: &azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionKeyVaultReference{KeyVaultSecretId: "https://acme-kv.vault.azure.net/secrets/db-password"},
	}}
	identity := func(kind azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionIdentityType) *azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionIdentity {
		return &azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionIdentity{Type: kind}
	}
	cases := []struct {
		name     string
		spec     *flexSpec
		want     azurefunctionappflexconsumptionv1alpha1.AzureFunctionAppFlexConsumptionIdentityType
		wantSome bool
	}{
		{"no identity, no Key Vault", &flexSpec{}, 0, false},
		{"no identity, Key Vault", &flexSpec{AppSettings: keyVault}, system, true},
		{"user-assigned, no Key Vault", &flexSpec{Identity: identity(user)}, user, true},
		{"user-assigned, Key Vault", &flexSpec{Identity: identity(user), AppSettings: keyVault}, systemUser, true},
		{"system-assigned, Key Vault", &flexSpec{Identity: identity(system), AppSettings: keyVault}, system, true},
		{"both, Key Vault", &flexSpec{Identity: identity(systemUser), AppSettings: keyVault}, systemUser, true},
	}
	for _, c := range cases {
		got, some := identityType(c.spec)
		if some != c.wantSome || got != c.want {
			t.Errorf("%s: got %v (%v), want %v (%v)", c.name, got, some, c.want, c.wantSome)
		}
	}
}
