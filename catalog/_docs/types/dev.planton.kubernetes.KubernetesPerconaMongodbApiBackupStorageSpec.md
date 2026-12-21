# KubernetesPerconaMongodbApiBackupStorageSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBackupStorageSpec is one backup storage: its
type and the matching block. Faithful to upstream BackupStorageSpec.

Keyless is the production choice where the cloud allows it: `gcs` with
`keyless: true` on GKE (Workload Identity), `s3` with `keyless: true` on
EKS (IRSA or EKS Pod Identity), `oci` with `okeWorkloadIdentity` on OKE.
Each authenticates as the pod group's ServiceAccount. The operator reads
storage too (to check a backup before a restore and to delete old ones), so
the KubernetesPerconaMongoOperator's own workload identity needs the same
access.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `type` | `string` |  |  |  |
| `main` | `bool` |  |  |  |
| `s3` | [`KubernetesPerconaMongodbApiBackupStorageS3Spec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageS3Spec.md) |  |  |  |
| `minio` | [`KubernetesPerconaMongodbApiBackupStorageMinioSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageMinioSpec.md) |  |  |  |
| `gcs` | [`KubernetesPerconaMongodbApiBackupStorageGCSSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageGCSSpec.md) |  |  |  |
| `azure` | [`KubernetesPerconaMongodbApiBackupStorageAzureSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageAzureSpec.md) |  |  |  |
| `oss` | [`KubernetesPerconaMongodbApiBackupStorageOSSSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageOSSSpec.md) |  |  |  |
| `filesystem` | [`KubernetesPerconaMongodbApiBackupStorageFilesystemSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageFilesystemSpec.md) |  |  |  |
| `oci` | [`KubernetesPerconaMongodbApiBackupStorageOCISpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageOCISpec.md) |  |  |  |

## Field Details

### type

`string`

Which storage this is: `s3`, `gcs`, `azure`, `minio`, `oss`, `oci` or
`filesystem`.

- rule: {"string":{"in":["s3","gcs","azure","minio","oss","oci","filesystem"]}}

### main

`bool`

The main storage: where point-in-time oplog chunks go and where tasks
without a storageName write. Exactly one when there are several.

### s3

[`KubernetesPerconaMongodbApiBackupStorageS3Spec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageS3Spec.md)

Amazon S3, or an S3-compatible store (Cloudflare R2, MinIO with SigV4).

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupStorageS3Spec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageS3Spec.md) page.

- rule: Choose how backups authenticate to the bucket: keyless: true to use the pods' workload identity, or credentialsSecret to name a Secret holding keys. Set exactly one.

### minio

[`KubernetesPerconaMongodbApiBackupStorageMinioSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageMinioSpec.md)

MinIO, or another S3-compatible store that does not support AWS SDK v2's
signing (SigV4). Needs PBM 2.12.0 or later.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupStorageMinioSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageMinioSpec.md) page.

### gcs

[`KubernetesPerconaMongodbApiBackupStorageGCSSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageGCSSpec.md)

Google Cloud Storage.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupStorageGCSSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageGCSSpec.md) page.

- rule: Choose how backups authenticate to the bucket: keyless: true to use the pods' workload identity, or credentialsSecret to name a Secret holding keys. Set exactly one.

### azure

[`KubernetesPerconaMongodbApiBackupStorageAzureSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageAzureSpec.md)

Azure Blob Storage.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupStorageAzureSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageAzureSpec.md) page.

### oss

[`KubernetesPerconaMongodbApiBackupStorageOSSSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageOSSSpec.md)

Alibaba Cloud OSS. Needs PBM 2.12.0 or later.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupStorageOSSSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageOSSSpec.md) page.

### filesystem

[`KubernetesPerconaMongodbApiBackupStorageFilesystemSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageFilesystemSpec.md)

A filesystem path every agent mounts (an NFS share, through
`backup.volumeMounts`).

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupStorageFilesystemSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageFilesystemSpec.md) page.

### oci

[`KubernetesPerconaMongodbApiBackupStorageOCISpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageOCISpec.md)

Oracle Cloud Infrastructure Object Storage.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupStorageOCISpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageOCISpec.md) page.

## Validation Rules

- `storage.type_matches_block`: A storage's type names the block it uses: set the s3, gcs, azure, minio, oss, oci or filesystem block that matches type, and no other.
- `storage.no_s3_on_gcs`: The operator refuses an s3 storage on storage.googleapis.com. Use type gcs instead: with keyless: true on GKE Workload Identity, or a credentialsSecret holding a service account key.

## Used By

- KubernetesMongodb
