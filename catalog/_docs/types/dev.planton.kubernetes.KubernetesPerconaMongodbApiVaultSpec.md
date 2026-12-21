# KubernetesPerconaMongodbApiVaultSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiVaultSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiVaultSpec is HashiCorp Vault (or OpenBao) as the
source of the system users' passwords. Faithful to upstream VaultSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `endpointURL` | `string \| valueFrom` | yes |  | KubernetesOpenBao (`status.outputs.api_endpoint`) |
| `tlsSecret` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `syncUsers` | [`KubernetesPerconaMongodbApiSyncUsersSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiSyncUsersSpec.md) |  |  |  |
| `reinitInterval` | `string` |  |  |  |
| `requestInterval` | `string` |  |  |  |

## Field Details

### endpointURL

`string | valueFrom` · required

Vault's address. A KubernetesOpenBao's API endpoint by default.

- references: KubernetesOpenBao (`status.outputs.api_endpoint`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesOpenBao, name: <that resource's name>, fieldPath: status.outputs.api_endpoint}}

### tlsSecret

`string | valueFrom`

A Secret holding the CA that signs Vault's certificate.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### syncUsers

[`KubernetesPerconaMongodbApiSyncUsersSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiSyncUsersSpec.md)

Reads the system users' passwords from Vault.

Its fields are described once, on the [KubernetesPerconaMongodbApiSyncUsersSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiSyncUsersSpec.md) page.

### reinitInterval

`string` · optional (explicit presence)

How often the operator re-authenticates to Vault, as a Go duration.

### requestInterval

`string` · optional (explicit presence)

RequestInterval controls how often the operator queries Vault for the
users secret. If unset, Vault is queried on every reconciliation. Set
this to reduce the request rate against Vault for clusters that don't
need near-instant credential propagation.

## Validation Rules

- `vault.endpoint_is_url`: endpointURL must be a URL, such as https://vault.example.com:8200.

## Used By

- KubernetesMongodb
