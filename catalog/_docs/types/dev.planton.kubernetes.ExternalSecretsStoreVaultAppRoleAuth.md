# ExternalSecretsStoreVaultAppRoleAuth

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ExternalSecretsStoreVaultAppRoleAuth` -- described once here; every kind that holds it links to this page.

Vault AppRole authentication.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `path` | `string` |  |  |  |
| `roleId` | `string` | yes |  |  |
| `secretId` | `string` (sensitive) | yes |  |  |

## Field Details

### path

`string`

Mount path of the AppRole auth method. Empty = upstream default
("approle").

### roleId

`string` · required

The AppRole role ID (public half).

- rule: {"required":true}

### secretId

`string` · required · sensitive

The AppRole secret ID (secret half). The modules materialize it as a
Kubernetes Secret the store references.

- rule: {"required":true}

## Used By

- KubernetesClusterSecretStore
- KubernetesSecretStore
