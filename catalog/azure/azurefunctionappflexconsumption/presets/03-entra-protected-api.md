# Entra-Protected API

This preset deploys a .NET isolated function API behind App Service's built-in authentication: Azure validates Entra ID tokens at the platform layer -- before any request reaches function code -- with Application Insights telemetry wired in.

## When to Use

- Internal APIs that every caller must authenticate to with an organizational identity
- Function backends consumed by SPAs or services that already hold Entra tokens
- Teams that want auth enforced by the platform rather than re-implemented per function

## Key Configuration Choices

- **`unauthenticatedAction: RETURN_401`** -- APIs reject anonymous requests outright; use the login-redirect default only for browser-facing apps
- **The secret lives in `appSettings`, by NAME** -- `clientSecretSettingName` points at `AAD_CLIENT_SECRET`, a setting read from Key Vault (`valueFromKeyVault`); the auth block itself never carries a secret. A Flex app reads Key Vault with its system-assigned identity, which the module turns on: grant it (`identity_principal_id`) Key Vault Secrets User on the vault
- **`login.tokenStoreEnabled: true`** -- durably stores tokens so `/.auth/me` and token refresh work
- **`applicationInsightsConnectionString`** -- references the `AzureApplicationInsights` resource's output; requests, dependencies, and exceptions land in APM automatically

## Placeholders to Replace

| Placeholder | Description | Where to Find |
| --- | --- | --- |
| `<your-resource-group>` | The Planton name of your `AzureResourceGroup` resource | Planton console |
| `<your-flex-service-plan>` | The Planton name of your FC1-SKU `AzureServicePlan` | Planton console |
| `<your-storage-account>` | The `AzureStorageAccount` holding the deployment container | Planton console |
| `<your-deployment-container>` | The `AzureStorageContainer` holding the code package | Planton console |
| `<your-application-insights>` | The Planton name of your `AzureApplicationInsights` resource | Planton console |
| `<your-entra-app-client-id>` | The Entra app registration's application (client) ID | Entra admin center -> App registrations |
| `<your-tenant-id>` | Your Entra tenant GUID | Entra admin center -> Overview |
| `<your-key-vault>`, `<your-secret>` | The vault and secret holding the client secret (a versionless secret URI) | The vault's secret page |

## Related Presets

- **Node HTTP API** -- the warm-path HTTP shape
- **Identity-Secured Worker** -- the credential-free storage-auth shape
