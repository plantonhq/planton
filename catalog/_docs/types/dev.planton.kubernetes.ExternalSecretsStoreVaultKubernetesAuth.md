# ExternalSecretsStoreVaultKubernetesAuth

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ExternalSecretsStoreVaultKubernetesAuth` -- described once here; every kind that holds it links to this page.

Vault Kubernetes authentication.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `mountPath` | `string` |  |  |  |
| `role` | `string` | yes |  |  |
| `serviceAccountName` | `string \| valueFrom` |  |  | KubernetesServiceAccount (`status.outputs.service_account_name`) |

## Field Details

### mountPath

`string`

Mount path of the Kubernetes auth method. Empty = upstream default
("kubernetes").

### role

`string` · required

Vault role to authenticate as (bound to ServiceAccounts server-side).

- rule: {"required":true}

### serviceAccountName

`string | valueFrom`

ServiceAccount whose token is presented to Vault. Accepts a literal
name or a reference to a KubernetesServiceAccount resource's output.
Empty = the operator's own ServiceAccount.

- references: KubernetesServiceAccount (`status.outputs.service_account_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesServiceAccount, name: <that resource's name>, fieldPath: status.outputs.service_account_name}}

## Used By

- KubernetesClusterSecretStore
- KubernetesSecretStore
