# KubernetesPerconaMongodbApiBackupStorageS3Spec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageS3Spec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBackupStorageS3Spec is an Amazon S3 bucket or an
S3-compatible store. Faithful to upstream BackupStorageS3Spec, plus
`keyless`, the manifest's word for "no credentials Secret".

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `bucket` | `string` | yes |  |  |
| `prefix` | `string` |  |  |  |
| `region` | `string` |  |  |  |
| `endpointUrl` | `string` |  |  |  |
| `credentialsSecret` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `uploadPartSize` | `int32` |  |  |  |
| `maxUploadParts` | `int32` |  |  |  |
| `storageClass` | `string` |  |  |  |
| `insecureSkipTLSVerify` | `bool` |  |  |  |
| `forcePathStyle` | `bool` |  |  |  |
| `debugLogLevels` | `string` |  |  |  |
| `retryer` | [`KubernetesPerconaMongodbApiS3Retryer`](dev.planton.kubernetes.KubernetesPerconaMongodbApiS3Retryer.md) |  |  |  |
| `serverSideEncryption` | [`KubernetesPerconaMongodbApiS3ServiceSideEncryption`](dev.planton.kubernetes.KubernetesPerconaMongodbApiS3ServiceSideEncryption.md) |  |  |  |
| `keyless` | `bool` |  |  |  |

## Field Details

### bucket

`string` · required

The bucket's name.

- rule: {"string":{"minLen":"1"}}

### prefix

`string`

A path inside the bucket that backups go under.

### region

`string`

The bucket's region.

### endpointUrl

`string`

The endpoint of an S3-compatible store (Cloudflare R2's
`https://<account>.r2.cloudflarestorage.com`, a MinIO URL). Unset for
Amazon S3.

### credentialsSecret

`string | valueFrom`

A Secret holding keys, under `AWS_ACCESS_KEY_ID` and
`AWS_SECRET_ACCESS_KEY` (and `AWS_SESSION_TOKEN` for temporary keys). A
KubernetesSecret by default. Set it, or `keyless: true` on EKS.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### uploadPartSize

`int32`

The size, in bytes, of each multipart upload part.

### maxUploadParts

`int32`

The most parts one multipart upload may have.

### storageClass

`string`

The S3 storage class objects are written with (`STANDARD`,
`STANDARD_IA`).

### insecureSkipTLSVerify

`bool`

Skips TLS verification of the endpoint. Development only.

### forcePathStyle

`bool` · optional (explicit presence)

Addresses the bucket by path (`endpoint/bucket`) instead of by host
(`bucket.endpoint`). Many S3-compatible stores need it.

### debugLogLevels

`string`

The AWS SDK's debug log levels, comma-separated.

### retryer

[`KubernetesPerconaMongodbApiS3Retryer`](dev.planton.kubernetes.KubernetesPerconaMongodbApiS3Retryer.md)

How PBM retries failed requests.

Its fields are described once, on the [KubernetesPerconaMongodbApiS3Retryer](dev.planton.kubernetes.KubernetesPerconaMongodbApiS3Retryer.md) page.

### serverSideEncryption

[`KubernetesPerconaMongodbApiS3ServiceSideEncryption`](dev.planton.kubernetes.KubernetesPerconaMongodbApiS3ServiceSideEncryption.md)

Server-side encryption: S3-managed keys, a KMS key, or a customer key.

Its fields are described once, on the [KubernetesPerconaMongodbApiS3ServiceSideEncryption](dev.planton.kubernetes.KubernetesPerconaMongodbApiS3ServiceSideEncryption.md) page.

### keyless

`bool`

Authenticates as the pod's workload identity instead of keys: on EKS,
the IAM role the pod group's KubernetesServiceAccount assumes through
IRSA or EKS Pod Identity (PBM uses the AWS SDK's default credential
chain). Set it instead of `credentialsSecret`; every pod group that runs
the backup agent then needs `serviceAccountName`.

The manifest's own word: the operator spells keyless as a storage with
no `credentialsSecret`, so this field never reaches the object.

## Validation Rules

- `s3.keyless_or_secret`: Choose how backups authenticate to the bucket: keyless: true to use the pods' workload identity, or credentialsSecret to name a Secret holding keys. Set exactly one.

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
