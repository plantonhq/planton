# KubernetesPerconaMongodbApiBackupStorageGCSSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageGCSSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBackupStorageGCSSpec is a Google Cloud Storage
bucket. Faithful to upstream BackupStorageGCSSpec, plus `keyless`, the
manifest's word for "no credentials Secret". Needs crVersion 1.23.0 for
keyless.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `bucket` | `string \| valueFrom` | yes |  | GcpGcsBucket (`status.outputs.bucket_name`) |
| `prefix` | `string` |  |  |  |
| `credentialsSecret` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `chunkSize` | `int32` |  |  |  |
| `retryer` | [`KubernetesPerconaMongodbApiGCSRetryer`](dev.planton.kubernetes.KubernetesPerconaMongodbApiGCSRetryer.md) |  |  |  |
| `keyless` | `bool` |  |  |  |

## Field Details

### bucket

`string | valueFrom` · required

The bucket's name. A GcpGcsBucket by default, through its `bucket_name`
output, so the storage follows the bucket the same resource set declares;
a literal names a bucket outside the catalog.

- references: GcpGcsBucket (`status.outputs.bucket_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: GcpGcsBucket, name: <that resource's name>, fieldPath: status.outputs.bucket_name}}

### prefix

`string`

A path inside the bucket that backups go under.

### credentialsSecret

`string | valueFrom`

A Secret holding a service account key, under the keys `GCS_CLIENT_EMAIL`
and `GCS_PRIVATE_KEY`. A KubernetesSecret by default. Set it, or
`keyless: true`.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### chunkSize

`int32`

The size, in bytes, of each upload chunk.

### retryer

[`KubernetesPerconaMongodbApiGCSRetryer`](dev.planton.kubernetes.KubernetesPerconaMongodbApiGCSRetryer.md)

How PBM retries failed requests.

Its fields are described once, on the [KubernetesPerconaMongodbApiGCSRetryer](dev.planton.kubernetes.KubernetesPerconaMongodbApiGCSRetryer.md) page.

### keyless

`bool`

Authenticates as the pod's workload identity instead of a key: on GKE,
the Google service account the pod group's KubernetesServiceAccount is
bound to through Workload Identity (PBM uses Application Default
Credentials). Set it instead of `credentialsSecret`; every pod group
that runs the backup agent then needs `serviceAccountName`. The bucket
grants that Google service account object access. The Percona Operator
for MongoDB reads the bucket too (it checks a backup before a restore
and deletes a backup's data), so the KubernetesPerconaMongoOperator
carries a keyless identity of its own that the bucket also grants.

The manifest's own word: the operator spells keyless as a storage with
no `credentialsSecret`, so this field never reaches the object.

## Validation Rules

- `gcs.keyless_or_secret`: Choose how backups authenticate to the bucket: keyless: true to use the pods' workload identity, or credentialsSecret to name a Secret holding keys. Set exactly one.

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
