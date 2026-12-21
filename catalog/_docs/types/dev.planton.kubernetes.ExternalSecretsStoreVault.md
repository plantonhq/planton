# ExternalSecretsStoreVault

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ExternalSecretsStoreVault` -- described once here; every kind that holds it links to this page.

HashiCorp Vault / OpenBao KV backend.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `server` | `string` | yes |  |  |
| `path` | `string` |  |  |  |
| `version` | `string` |  | `v2` |  |
| `namespace` | `string` |  |  |  |
| `caBundle` | `string` |  |  |  |
| `token` | [`ExternalSecretsStoreVaultTokenAuth`](dev.planton.kubernetes.ExternalSecretsStoreVaultTokenAuth.md) |  |  |  |
| `appRole` | [`ExternalSecretsStoreVaultAppRoleAuth`](dev.planton.kubernetes.ExternalSecretsStoreVaultAppRoleAuth.md) |  |  |  |
| `kubernetes` | [`ExternalSecretsStoreVaultKubernetesAuth`](dev.planton.kubernetes.ExternalSecretsStoreVaultKubernetesAuth.md) |  |  |  |

## Field Details

### server

`string` · required

Vault/OpenBao server URL, e.g. "https://vault.example.com:8200".

- rule: {"required":true,"string":{"uri":true}}

### path

`string`

Mount path of the KV secrets engine (e.g. "secret"). Empty = upstream
default ("secret").

### version

`string` · optional (explicit presence)

KV engine version. "v2" (versioned secrets, the modern default) or "v1".

- default: `v2`
- rule: {"string":{"in":["v1","v2"]}}

### namespace

`string`

Vault Enterprise / OpenBao namespace. Empty = the root namespace.

### caBundle

`string`

PEM CA bundle to trust the server's TLS certificate (private CAs).

### token

[`ExternalSecretsStoreVaultTokenAuth`](dev.planton.kubernetes.ExternalSecretsStoreVaultTokenAuth.md)

Static Vault token. The modules materialize it as a Kubernetes Secret
the store references. Tokens expire — prefer kubernetes auth for
anything long-lived.

Its fields are described once, on the [ExternalSecretsStoreVaultTokenAuth](dev.planton.kubernetes.ExternalSecretsStoreVaultTokenAuth.md) page.

### appRole

[`ExternalSecretsStoreVaultAppRoleAuth`](dev.planton.kubernetes.ExternalSecretsStoreVaultAppRoleAuth.md)

AppRole: machine identity via role_id + secret_id.

Its fields are described once, on the [ExternalSecretsStoreVaultAppRoleAuth](dev.planton.kubernetes.ExternalSecretsStoreVaultAppRoleAuth.md) page.

### kubernetes

[`ExternalSecretsStoreVaultKubernetesAuth`](dev.planton.kubernetes.ExternalSecretsStoreVaultKubernetesAuth.md)

Kubernetes auth: the cluster's ServiceAccount token is exchanged for
a Vault token — keyless from the cluster's perspective, the
production posture for in-cluster Vault/OpenBao.

Its fields are described once, on the [ExternalSecretsStoreVaultKubernetesAuth](dev.planton.kubernetes.ExternalSecretsStoreVaultKubernetesAuth.md) page.

## Validation Rules

- `esostore.vault.auth_required`: Select how ESO authenticates to Vault/OpenBao — set exactly one of token, app_role, or kubernetes

## Used By

- KubernetesClusterSecretStore
- KubernetesSecretStore
