# KubernetesPerconaMongodbApiSyncUsersSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiSyncUsersSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiSyncUsersSpec is where in Vault the system
users' passwords live and how the operator logs in. Faithful to upstream
SyncUsersSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `role` | `string` |  |  |  |
| `tokenSecret` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `serviceAccountName` | `string \| valueFrom` |  |  | KubernetesServiceAccount (`status.outputs.service_account_name`) |
| `mountPath` | `string` |  |  |  |
| `keyPath` | `string` |  |  |  |

## Field Details

### role

`string`

The Vault Kubernetes auth role.

### tokenSecret

`string | valueFrom`

A Secret holding a Vault token, instead of Kubernetes auth.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### serviceAccountName

`string | valueFrom`

ServiceAccountName is the service account in the cluster's namespace
that the operator uses for Vault Kubernetes auth when TokenSecret is
empty. The operator requests a short-lived token for it with the
audience "vault", so the Vault role must be bound to this service
account and have audience=vault. Required when TokenSecret is empty.

- references: KubernetesServiceAccount (`status.outputs.service_account_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesServiceAccount, name: <that resource's name>, fieldPath: status.outputs.service_account_name}}

### mountPath

`string`

The secrets engine's mount path.

### keyPath

`string`

The path of the users' secret within the mount.

## Used By

- KubernetesMongodb
