# Identity-Secured Worker

This preset deploys a Python processing worker with a fully credential-free posture: the app reaches its deployment storage and the Functions host's own storage as a user-assigned managed identity, and the classic username/password publishing path is closed -- no storage key or deploy password exists anywhere in the configuration.

## When to Use

- Queue, event, and blob processing where idle cost must be zero
- Environments with a no-static-credentials policy
- Workloads that want the 4 GB instance size for memory-heavy processing

## Key Configuration Choices

- **`USER_ASSIGNED_IDENTITY` storage auth** -- no key travels anywhere. The module writes the host's storage connection by the identity (`AzureWebJobsStorage__blobServiceUri`, `__queueServiceUri`, `__tableServiceUri`, `__credential`, `__managedIdentityResourceId`), so timers, queue and blob triggers run keyless. The identity exists before the app, so its three roles on the storage account ("Storage Blob Data Owner", "Storage Queue Data Contributor", "Storage Table Data Contributor") can be granted in the same deployment, one `AzureRoleAssignment` each
- **`webdeployPublishBasicAuthenticationEnabled: false`** -- closes basic-auth publishing; pair with identity-based CI/CD (the `site_credential_password` output stops being usable)
- **`instanceMemoryInMb: 4096`** -- the largest flex instance size, for memory-heavy batches
- **No `alwaysReady` pool** -- a worker tolerates cold starts; the app costs nothing idle

## Placeholders to Replace

| Placeholder | Description | Where to Find |
| --- | --- | --- |
| `<your-resource-group>` | The Planton name of your `AzureResourceGroup` resource | Planton console |
| `<your-flex-service-plan>` | The Planton name of your FC1-SKU `AzureServicePlan` | Planton console |
| `<your-storage-account>` | The `AzureStorageAccount` holding the deployment container; its blob endpoint output is the app's storage endpoint | Planton console |
| `<your-deployment-container>` | The `AzureStorageContainer` holding the code package | Planton console |
| `<your-user-assigned-identity>` | The `AzureUserAssignedIdentity` the app reaches its storage with | Planton console |

## Related Presets

- **Node HTTP API** -- the warm-path HTTP shape
- **Entra-Protected API** -- the platform-authenticated shape
