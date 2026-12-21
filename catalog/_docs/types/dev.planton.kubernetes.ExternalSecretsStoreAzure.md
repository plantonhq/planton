# ExternalSecretsStoreAzure

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ExternalSecretsStoreAzure` -- described once here; every kind that holds it links to this page.

Azure Key Vault backend.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `vaultUrl` | `string \| valueFrom` | yes |  | AzureKeyVault (`status.outputs.vault_uri`) |
| `tenantId` | `string` |  |  |  |
| `authType` | `string` |  | `WorkloadIdentity` |  |
| `identityId` | `string` |  |  |  |
| `serviceAccountName` | `string \| valueFrom` |  |  | KubernetesServiceAccount (`status.outputs.service_account_name`) |
| `serviceAccountNamespace` | `string` |  |  |  |
| `clientId` | `string` |  |  |  |
| `clientSecret` | `string` (sensitive) |  |  |  |

## Field Details

### vaultUrl

`string | valueFrom` · required

Key Vault data-plane URL, e.g. "https://my-vault.vault.azure.net".
Reference an AzureKeyVault's vault_uri output -- in a composed
environment the reference is also the deploy-ordering edge, so the
vault exists before the store starts validating against it -- or pass
the literal URL of an existing vault. The store READS from the vault
(access, not containment), which is why the reference does not nest
the store inside it.

- references: AzureKeyVault (`status.outputs.vault_uri`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: AzureKeyVault, name: <that resource's name>, fieldPath: status.outputs.vault_uri}}

### tenantId

`string`

Entra (Azure AD) tenant the identity lives in. Required for
service-principal auth.

With workload identity, name the tenant exactly once. external-secrets
reads it from this field, or from the referenced ServiceAccount's
`azure.workload.identity/tenant-id` annotation, and refuses a store that
has both, even when they agree (the store reads InvalidProviderConfig,
"unable to create client"). The annotation is written by any kind whose
AKS workload-identity arm sets a tenant (KubernetesServiceAccount,
KubernetesExternalSecretsOperator), so leave this empty when that
ServiceAccount carries one. When neither names it and no
service_account_name is set, the tenant is the one the
azure-workload-identity webhook gives external-secrets' own pod.

### authType

`string` · optional (explicit presence)

How ESO authenticates to the vault.
"WorkloadIdentity": federate via the referenced ServiceAccount (or the
  operator's ambient identity) — the keyless AKS posture.
"ManagedIdentity": the cluster's (or identity_id's) managed identity —
  AKS without Workload Identity.
"ServicePrincipal": client_id + client_secret below — the fallback for
  clusters outside Azure.

- default: `WorkloadIdentity`
- rule: {"string":{"in":["ServicePrincipal","ManagedIdentity","WorkloadIdentity"]}}

### identityId

`string`

Client ID of a specific user-assigned managed identity (auth_type
ManagedIdentity) or of the Entra app to federate with (auth_type
WorkloadIdentity, when not carried by the ServiceAccount's annotation).

### serviceAccountName

`string | valueFrom`

Keyless auth: ServiceAccount whose AKS Workload Identity binding
authorizes the reads (auth_type WorkloadIdentity). Accepts a literal
name or a reference to a KubernetesServiceAccount resource's output.

- references: KubernetesServiceAccount (`status.outputs.service_account_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesServiceAccount, name: <that resource's name>, fieldPath: status.outputs.service_account_name}}

### serviceAccountNamespace

`string`

Namespace of service_account_name. Required on a ClusterSecretStore;
defaults to the store's own namespace on a SecretStore.

### clientId

`string`

Service-principal application (client) ID (auth_type ServicePrincipal).
Both halves must be set together; the modules materialize the secret as
a Kubernetes Secret the store references.

### clientSecret

`string` · sensitive

Service-principal client secret (the secret half).

## Validation Rules

- `esostore.azure.sp_paired`: client_id and client_secret form one service-principal credential — set both or neither
- `esostore.azure.sp_fields`: ServicePrincipal auth needs tenant_id, client_id, and client_secret

## Used By

- KubernetesClusterSecretStore
- KubernetesSecretStore
