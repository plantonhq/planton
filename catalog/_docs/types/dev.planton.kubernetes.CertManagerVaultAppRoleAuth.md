# CertManagerVaultAppRoleAuth

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerVaultAppRoleAuth` -- described once here; every kind that holds it links to this page.

Vault AppRole authentication.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `path` | `string` | yes |  |  |
| `roleId` | `string` | yes |  |  |
| `secretId` | `string` (sensitive) | yes |  |  |

## Field Details

### path

`string` · required

Mount path of the AppRole auth method (e.g. "approle").

- rule: {"required":true}

### roleId

`string` · required

AppRole role ID.

- rule: {"required":true}

### secretId

`string` · required · sensitive

AppRole secret ID. Materialized as a Kubernetes Secret by the module.

- rule: {"required":true}

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
