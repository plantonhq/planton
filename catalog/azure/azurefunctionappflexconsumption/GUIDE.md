# Azure Function App Flex Consumption -- Operational Guide

Judgment calls that matter when you run Flex Consumption apps in production.

## The plan tier is a hard gate, checked before anything else

Azure rejects app creation on any plan whose SKU is not FC1 ("the sku name is ... which is not valid for a flex consumption function app") -- and the check runs against the LIVE plan, so a plan re-tiered after the reference was wired still fails. Keep flex apps on dedicated FC1 plans; one plan hosts many apps and costs nothing at rest. Flex Consumption is also not offered in every region -- verify availability before committing a region, because region is ForceNew. Live-proven: FC1 is available in centralus (the fixture resource group's region); both smoke lanes create there in about a minute.

## Storage: pick the auth mode deliberately

The app's code package lives in the container named by `storageContainerName`, inside the account whose blob endpoint is `storageBlobEndpoint` (reference the `AzureStorageAccount`'s `primary_blob_endpoint` output: only the account knows its real endpoint, and partitioned-DNS accounts answer on a different hostname). The same account is the Functions host's own storage: its leases, timer schedules and blob-trigger receipts. The auth mode decides your credential posture for both:

- **Connection-string** (`STORAGE_ACCOUNT_CONNECTION_STRING`): the simplest mode. Azure derives the connection string from the account and your `storageAccessKey`, and writes it as the `DEPLOYMENT_STORAGE_CONNECTION_STRING` and `AzureWebJobsStorage` app settings (filtered from reads -- you will never see them in `appSettings`). A rotated storage key must be updated in the manifest before the next apply.
- **User-assigned identity** (`USER_ASSIGNED_IDENTITY`): credential-free, and the recommended production posture. The identity exists before the app, so grant it on the storage account in the same deployment: "Storage Blob Data Owner" (the host's blobs and leases, and the package), "Storage Queue Data Contributor" (blob triggers) and "Storage Table Data Contributor" (the host's diagnostic events), one `AzureRoleAssignment` each. The same identity must be attached via `identity.identityIds` AND named in `storageUserAssignedIdentityId`.
- **System-assigned identity** (`SYSTEM_ASSIGNED_IDENTITY`): credential-free, but its grants are day-2 by construction -- the identity exists only after the app does. Create the app, then grant its `identity_principal_id` the same three roles; package deployments and non-HTTP triggers fail until they land. Live-proven: ARM does not validate storage access at create -- the site object succeeds without the grants. Do not treat a green create as proof the package path works.

In both identity modes Azure's provider writes no host storage setting, so the module writes the host's connection by identity, as Azure's portal does: `AzureWebJobsStorage__blobServiceUri`, `__queueServiceUri` and `__tableServiceUri` (the blob endpoint's host with its service swapped), `AzureWebJobsStorage__credential = managedidentity`, and `AzureWebJobsStorage__managedIdentityResourceId` for a user-assigned identity. Without them every trigger but HTTP fails. These names are refused in `appSettings`; host storage on a second account is not modeled.

## The write-only class: what imports cannot recover

Azure never returns these on reads -- re-supplying them in the manifest is expected, not drift:

- `storageAccessKey` -- in connection-string mode it comes back only embedded in the `AzureWebJobsStorage` app setting; in the identity modes it never comes back at all. Live-proven: a blind import of the connection-string smoke still re-plans empty (the key is re-supplied from the manifest; Azure's omission is not drift).
- `package` -- consumed by the publish endpoint, never stored. An import leaves it unset, and the next apply that names one publishes it.
- `siteConfig.appServiceLogs` -- applied on UPDATE operations only and never read back; expect the portal, not the manifest, to reflect its drift. On a fresh create the block lands on the first subsequent update.
- `siteConfig.elasticInstanceMinimum` -- accepted on the wire but never returned on this hosting model; `alwaysReady` is the flex-native warm-instance mechanism, prefer it.

## Always-ready pools are the only idle cost -- and the only cold-start cure

Everything else in a flex app bills per execution. Each `alwaysReady` entry keeps N instances warm for a scope ("http", "durable", "blob", or "function:{name}") and bills for their uptime. The counts' sum must stay within `maximumInstanceCount` (Azure enforces at apply time -- a sum rule manifest validation cannot express). Azure lower-cases pool names on save; treat them case-insensitively.

## Shipping code: a registry package, published by digest

`package` names a zip in an OCI registry by `repository` and `digest` (push it with `oras push <registry>/<repository>:<tag> app.zip`, then copy the digest). Lay the zip out as Azure Functions runs it -- `host.json` at the root, dependencies installed for Linux -- because Flex Consumption runs no build of its own. The deploy machine pulls it with its own registry credentials before the engine runs. The module creates and configures the app; right after the apply, the deploy publishes the package through Azure's deployment API (OneDeploy), signed in as the identity the apply used, so basic-auth publishing can stay off. Azure's deployment record names the digest, so a deploy whose app already runs it sends nothing, and only a new digest publishes. The provider's own `zip_deploy_file` isn't used: Flex refuses the older zip deploy endpoint it posts to. Flex has no deployment slots: a published package is live once Azure reports its deployment succeeded, and going back means publishing an earlier digest.

## Secrets: a value, a copy, or a Key Vault reference

Each entry in `appSettings` is a `name` with one source: `value` (configuration, never a credential), `secretValue` (written into the app's settings, encrypted at rest by App Service and readable by anyone who may list them), or `valueFromKeyVault` (the module writes `@Microsoft.KeyVault(SecretUri=...)` and the app reads the secret itself, so no copy exists outside the vault).

A Flex app reads every Key Vault reference with its **system-assigned** identity -- Azure's provider can't point the reads at another identity -- so any `valueFromKeyVault` turns that identity on (no identity block becomes system-assigned; user-assigned gains it). That identity needs Key Vault Secrets User on the vault, and it exists only once the app does: grant `identity_principal_id` after the first apply, then restart the app (App Service reads references when the app starts; otherwise it retries within 24 hours). Through the platform, a secret reference to a secret kept in Key Vault becomes a `valueFromKeyVault` and the grant and restart are done for you after each apply. A versionless URI picks up a new secret version within 24 hours, and at once on any configuration change.

## Easy Auth secrets live in app settings, never in the auth block

Every identity provider references its client secret by APP SETTING NAME (`clientSecretSettingName`); put the actual value in `appSettings` -- ideally as a setting read from Key Vault (`valueFromKeyVault`) -- and pin it with `stickySettings` if you use deployment slots. The health-check eviction time also travels as an app setting (`WEBSITE_HEALTHCHECK_MAXPINGFAILURES`) -- managed for you, filtered from reads.

## Hardening the deployment surface

`webdeployPublishBasicAuthenticationEnabled: false` closes the classic username/password publishing path and forces identity-based deployment -- pair it with identity-based storage auth for a credential-free posture. While basic auth IS enabled, the `site_credential_password` output is a working deploy credential; treat it like an admin password.
