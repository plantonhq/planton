package packagepublish

import (
	"context"
	"os"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/pkg/errors"

	azureprovider "github.com/plantonhq/planton/catalog/azure"
)

// AzureSignIn is the identity an Azure publish signs in as: the one the apply
// used. A client secret signs in as the application, a web identity token is
// exchanged for it, and neither leaves the machine's own identity (the Azure
// CLI, a managed identity, workload identity), the way azurerm signs in when
// the connection names no credential.
type AzureSignIn struct {
	TenantID       string
	SubscriptionID string
	ClientID       string
	ClientSecret   string
	// WebIdentityToken is a minted token Entra ID exchanges for ClientID.
	WebIdentityToken string
}

// AzureSignInFromProviderConfig reads the sign-in from the connection's
// provider config, as the Pulumi engine receives it.
func AzureSignInFromProviderConfig(config *azureprovider.AzureProviderConfig) AzureSignIn {
	if config == nil {
		return AzureSignIn{}
	}
	return AzureSignIn{
		TenantID:         config.GetTenantId(),
		SubscriptionID:   config.GetSubscriptionId(),
		ClientID:         config.GetClientId(),
		ClientSecret:     config.GetClientSecret(),
		WebIdentityToken: config.GetWebIdentity().GetWebIdentityToken(),
	}
}

// AzureSignInFromEnv reads the sign-in from the ARM_* variables an OpenTofu
// engine runs with (providerenvvars), over the process's own environment.
func AzureSignInFromEnv(env []string) AzureSignIn {
	values := map[string]string{}
	for _, entry := range append(os.Environ(), env...) {
		if key, value, ok := strings.Cut(entry, "="); ok {
			values[key] = value
		}
	}
	signIn := AzureSignIn{
		TenantID:       values["ARM_TENANT_ID"],
		SubscriptionID: values["ARM_SUBSCRIPTION_ID"],
		ClientID:       values["ARM_CLIENT_ID"],
		ClientSecret:   values["ARM_CLIENT_SECRET"],
	}
	if strings.EqualFold(values["ARM_USE_OIDC"], "true") {
		signIn.WebIdentityToken = values["ARM_OIDC_TOKEN"]
	}
	return signIn
}

// credential is the Azure credential the sign-in names.
func (s AzureSignIn) credential() (azcore.TokenCredential, error) {
	switch {
	case s.WebIdentityToken != "":
		if s.TenantID == "" || s.ClientID == "" {
			return nil, errors.New("a web identity sign-in needs the tenant and the application's client id")
		}
		token := s.WebIdentityToken
		return azidentity.NewClientAssertionCredential(s.TenantID, s.ClientID,
			func(_ context.Context) (string, error) { return token, nil }, nil)
	case s.ClientSecret != "":
		if s.TenantID == "" || s.ClientID == "" {
			return nil, errors.New("a client secret sign-in needs the tenant and the application's client id")
		}
		return azidentity.NewClientSecretCredential(s.TenantID, s.ClientID, s.ClientSecret, nil)
	default:
		return azidentity.NewDefaultAzureCredential(&azidentity.DefaultAzureCredentialOptions{TenantID: s.TenantID})
	}
}
