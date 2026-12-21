# KubernetesPerconaMongodbApiBackupStorageAzureSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageAzureSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBackupStorageAzureSpec is an Azure Blob Storage
container. Faithful to upstream BackupStorageAzureSpec. Key only at this
pin: PBM authenticates with the storage account key.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `container` | `string` |  |  |  |
| `prefix` | `string` |  |  |  |
| `credentialsSecret` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `endpointUrl` | `string` |  |  |  |

## Field Details

### container

`string`

The container's name.

### prefix

`string`

A path inside the container that backups go under.

### credentialsSecret

`string | valueFrom` · required

A Secret holding `AZURE_STORAGE_ACCOUNT_NAME` and
`AZURE_STORAGE_ACCOUNT_KEY` (or `AZURE_STORAGE_CONNECTION_STRING`). A
KubernetesSecret by default.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### endpointUrl

`string`

The Blob service endpoint, for a sovereign cloud or an emulator. Unset
for Azure's public cloud.

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
