# KubernetesPerconaMongodbApiPerconaServerMongoDBBackupStatus

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiPerconaServerMongoDBBackupStatus` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiPerconaServerMongoDBBackupStatus locates a
backup in storage. Faithful to upstream PerconaServerMongoDBBackupStatus,
which a restore's `backupSource` reuses: a restore reads `type`,
`destination` and the storage block; the other fields are a backup's
recorded status and are ignored here.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `type` | `string` |  |  |  |
| `state` | `string` |  |  |  |
| `waitingReason` | `string` |  |  |  |
| `destination` | `string` |  |  |  |
| `storageName` | `string` |  |  |  |
| `s3` | [`KubernetesPerconaMongodbApiBackupStorageS3Spec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageS3Spec.md) |  |  |  |
| `minio` | [`KubernetesPerconaMongodbApiBackupStorageMinioSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageMinioSpec.md) |  |  |  |
| `gcs` | [`KubernetesPerconaMongodbApiBackupStorageGCSSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageGCSSpec.md) |  |  |  |
| `azure` | [`KubernetesPerconaMongodbApiBackupStorageAzureSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageAzureSpec.md) |  |  |  |
| `oss` | [`KubernetesPerconaMongodbApiBackupStorageOSSSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageOSSSpec.md) |  |  |  |
| `filesystem` | [`KubernetesPerconaMongodbApiBackupStorageFilesystemSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageFilesystemSpec.md) |  |  |  |
| `oci` | [`KubernetesPerconaMongodbApiBackupStorageOCISpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageOCISpec.md) |  |  |  |
| `replsetNames` | `[]string` |  |  |  |
| `pbmName` | `string` |  |  |  |
| `size` | `string` |  |  |  |
| `snapshots` | [`[]KubernetesPerconaMongodbApiSnapshotInfos`](dev.planton.kubernetes.KubernetesPerconaMongodbApiSnapshotInfos.md) |  |  |  |
| `pbmPod` | `string` |  |  |  |
| `pbmPods` | `map<string, string>` |  |  |  |
| `error` | `string` |  |  |  |
| `start` | `string` |  |  |  |
| `completed` | `string` |  |  |  |
| `lastWriteAt` | `string` |  |  |  |
| `lastTransition` | `string` |  |  |  |
| `latestRestorableTime` | `string` |  |  |  |

## Field Details

### type

`string`

The backup's type: `logical`, `physical`, `incremental` or `external`.

### state

`string`

A backup's recorded status; a restore ignores it.

### waitingReason

`string`

WaitingReason identifies the blocker while State is waiting.

### destination

`string`

Where the backup is: `s3://bucket/prefix/<time>`, `gs://...`,
`azure://...`, `oss://...`.

### storageName

`string`

The storage it was taken to.

### s3

[`KubernetesPerconaMongodbApiBackupStorageS3Spec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageS3Spec.md)

The storage to read the backup from, when it is in an S3 bucket.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupStorageS3Spec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageS3Spec.md) page.

- rule: Choose how backups authenticate to the bucket: keyless: true to use the pods' workload identity, or credentialsSecret to name a Secret holding keys. Set exactly one.

### minio

[`KubernetesPerconaMongodbApiBackupStorageMinioSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageMinioSpec.md)

The storage to read the backup from, when it is in a MinIO bucket.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupStorageMinioSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageMinioSpec.md) page.

### gcs

[`KubernetesPerconaMongodbApiBackupStorageGCSSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageGCSSpec.md)

The storage to read the backup from, when it is in a Google Cloud Storage
bucket.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupStorageGCSSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageGCSSpec.md) page.

- rule: Choose how backups authenticate to the bucket: keyless: true to use the pods' workload identity, or credentialsSecret to name a Secret holding keys. Set exactly one.

### azure

[`KubernetesPerconaMongodbApiBackupStorageAzureSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageAzureSpec.md)

The storage to read the backup from, when it is in an Azure container.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupStorageAzureSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageAzureSpec.md) page.

### oss

[`KubernetesPerconaMongodbApiBackupStorageOSSSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageOSSSpec.md)

The storage to read the backup from, when it is in an OSS bucket.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupStorageOSSSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageOSSSpec.md) page.

### filesystem

[`KubernetesPerconaMongodbApiBackupStorageFilesystemSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageFilesystemSpec.md)

The storage to read the backup from, when it is in a shared filesystem.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupStorageFilesystemSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageFilesystemSpec.md) page.

### oci

[`KubernetesPerconaMongodbApiBackupStorageOCISpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageOCISpec.md)

The storage to read the backup from, when it is in an OCI bucket.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupStorageOCISpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageOCISpec.md) page.

### replsetNames

`[]string`

A backup's recorded status; a restore ignores it.

### pbmName

`string`

A backup's recorded status; a restore ignores it.

### size

`string`

A backup's recorded status; a restore ignores it.

### snapshots

[`[]KubernetesPerconaMongodbApiSnapshotInfos`](dev.planton.kubernetes.KubernetesPerconaMongodbApiSnapshotInfos.md)

A backup's recorded status; a restore ignores it.

Its fields are described once, on the [[]KubernetesPerconaMongodbApiSnapshotInfos](dev.planton.kubernetes.KubernetesPerconaMongodbApiSnapshotInfos.md) page.

### pbmPod

`string`

Deprecated: Use PBMPods instead

### pbmPods

`map<string, string>`

A backup's recorded status; a restore ignores it.

### error

`string`

A backup's recorded status; a restore ignores it.

### start

`string` · optional (explicit presence)

A backup's recorded status; a restore ignores it.

### completed

`string` · optional (explicit presence)

A backup's recorded status; a restore ignores it.

### lastWriteAt

`string` · optional (explicit presence)

A backup's recorded status; a restore ignores it.

### lastTransition

`string` · optional (explicit presence)

A backup's recorded status; a restore ignores it.

### latestRestorableTime

`string` · optional (explicit presence)

A backup's recorded status; a restore ignores it.

## Used By

- KubernetesMongodbRestore
