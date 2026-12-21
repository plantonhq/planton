# KubernetesMongodbRestore

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

KubernetesMongodbRestoreSpec restores a backup into a Percona Server for
MongoDB cluster: the psmdb.percona.com/v1 PerconaServerMongoDBRestore
custom resource, field for field.

A restore is a run, not a state: the operator runs it once and never reads
its spec again. So each declaration is its own run: the object is named
after the resource plus a hash of its spec, an unchanged spec applies as a
no-op, and a changed spec (another backup, a later point in time) starts a
new run. The outcome is the object's `status.state` (`ready` or `error`);
read it with `kubectl get perconaservermongodbrestore -n <namespace>`.

A restore from a physical or incremental backup stops every mongod and
rebuilds the cluster's StatefulSets, so the cluster takes no connections
until the run is ready; a restore from a logical backup writes into the
running cluster.

Name the backup (`backupName`, usually a reference to a
KubernetesMongodbBackup), or point at it in storage (`backupSource` with
its destination). With point-in-time recovery on, `pitr` replays the oplog
up to a moment or to the latest chunk. The cluster must be ready first,
which the KubernetesMongodb apply already waits for.

## Example

```yaml
# Full-surface manifest for the offline module proofs: a restore of a named
# backup into a cluster, rolled forward to a moment, restoring two
# namespaces with their users and roles and renaming one, across renamed
# replica sets.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesMongodbRestore
metadata:
  name: test-restore
spec:
  namespace:
    value: test-mongodb-ns
  clusterName:
    value: test-mongodb
  backupName:
    value: test-mongodb-nightly-2026-12-20
  storageName: gcs
  pitr:
    type: date
    date: "2026-12-20 23:45:00"
  selective:
    withUsersAndRoles: true
    namespaces:
      - appdb.orders
      - appdb.customers
    nsFrom: appdb.orders
    nsTo: appdb.orders_restored
  replsetRemapping:
    rs0: rs1
```

## Essential Settings

The settings most deployments decide. Every other setting is listed under Spec Fields, typed and validated the same way.

| Path | Type | Default | What it is |
|---|---|---|---|
| `spec.clusterName` | `string \| valueFrom` |  | The cluster to restore into. |
| `spec.backupName` | `string \| valueFrom` |  | A backup the cluster knows, by its PerconaServerMongoDBBackup name. |
| `spec.backupSource` | `KubernetesPerconaMongodbApiPerconaServerMongoDBBackupStatus` |  | A backup's location in storage, for a backup the cluster does not know (another cluster's, or one taken before a rebuild): its `type`, `destination` (`s3://bucket/prefix/<time>`, `gs://...`, `azure://...`) and the storage block to read it with. |
| `spec.backupSource.s3.bucket` | `string` |  | The bucket's name. |
| `spec.backupSource.s3.region` | `string` |  | The bucket's region. |
| `spec.backupSource.s3.credentialsSecret` | `string \| valueFrom` |  | A Secret holding keys, under `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` (and `AWS_SESSION_TOKEN` for temporary keys). |
| `spec.backupSource.s3.keyless` | `bool` |  | Authenticates as the pod's workload identity instead of keys: on EKS, the IAM role the pod group's KubernetesServiceAccount assumes through IRSA or EKS Pod Identity (PBM uses the AWS SDK's default credential chain). |
| `spec.backupSource.gcs.bucket` | `string \| valueFrom` |  | The bucket's name. |
| `spec.backupSource.gcs.credentialsSecret` | `string \| valueFrom` |  | A Secret holding a service account key, under the keys `GCS_CLIENT_EMAIL` and `GCS_PRIVATE_KEY`. |
| `spec.backupSource.gcs.keyless` | `bool` |  | Authenticates as the pod's workload identity instead of a key: on GKE, the Google service account the pod group's KubernetesServiceAccount is bound to through Workload Identity (PBM uses Application Default Credentials). |
| `spec.pitr` | `KubernetesPerconaMongodbApiPITRestoreSpec` |  | Replays the oplog after the backup: to a `date` or to the `latest` chunk. |

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`), KubernetesMongodb (`status.outputs.namespace`) |
| `spec.clusterName` | `string \| valueFrom` | yes |  | KubernetesMongodb (`status.outputs.cluster_name`) |
| `spec.backupName` | `string \| valueFrom` |  |  | KubernetesMongodbBackup (`status.outputs.backup_name`) |
| `spec.backupSource` | `KubernetesPerconaMongodbApiPerconaServerMongoDBBackupStatus` |  |  |  |
| `spec.backupSource.type` | `string` |  |  |  |
| `spec.backupSource.state` | `string` |  |  |  |
| `spec.backupSource.waitingReason` | `string` |  |  |  |
| `spec.backupSource.destination` | `string` |  |  |  |
| `spec.backupSource.storageName` | `string` |  |  |  |
| `spec.backupSource.s3` | `KubernetesPerconaMongodbApiBackupStorageS3Spec` |  |  |  |
| `spec.backupSource.s3.bucket` | `string` | yes |  |  |
| `spec.backupSource.s3.prefix` | `string` |  |  |  |
| `spec.backupSource.s3.region` | `string` |  |  |  |
| `spec.backupSource.s3.endpointUrl` | `string` |  |  |  |
| `spec.backupSource.s3.credentialsSecret` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.backupSource.s3.uploadPartSize` | `int32` |  |  |  |
| `spec.backupSource.s3.maxUploadParts` | `int32` |  |  |  |
| `spec.backupSource.s3.storageClass` | `string` |  |  |  |
| `spec.backupSource.s3.insecureSkipTLSVerify` | `bool` |  |  |  |
| `spec.backupSource.s3.forcePathStyle` | `bool` |  |  |  |
| `spec.backupSource.s3.debugLogLevels` | `string` |  |  |  |
| `spec.backupSource.s3.retryer` | `KubernetesPerconaMongodbApiS3Retryer` |  |  |  |
| `spec.backupSource.s3.retryer.numMaxRetries` | `int32` |  |  |  |
| `spec.backupSource.s3.retryer.minRetryDelay` | `string` |  |  |  |
| `spec.backupSource.s3.retryer.maxRetryDelay` | `string` |  |  |  |
| `spec.backupSource.s3.serverSideEncryption` | `KubernetesPerconaMongodbApiS3ServiceSideEncryption` |  |  |  |
| `spec.backupSource.s3.serverSideEncryption.sseAlgorithm` | `string` |  |  |  |
| `spec.backupSource.s3.serverSideEncryption.kmsKeyID` | `string` |  |  |  |
| `spec.backupSource.s3.serverSideEncryption.sseCustomerAlgorithm` | `string` |  |  |  |
| `spec.backupSource.s3.serverSideEncryption.sseCustomerKey` | `string` (sensitive) |  |  |  |
| `spec.backupSource.s3.keyless` | `bool` |  |  |  |
| `spec.backupSource.minio` | `KubernetesPerconaMongodbApiBackupStorageMinioSpec` |  |  |  |
| `spec.backupSource.minio.bucket` | `string` |  |  |  |
| `spec.backupSource.minio.prefix` | `string` |  |  |  |
| `spec.backupSource.minio.region` | `string` |  |  |  |
| `spec.backupSource.minio.endpointUrl` | `string` |  |  |  |
| `spec.backupSource.minio.credentialsSecret` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.backupSource.minio.partSize` | `int64` |  |  |  |
| `spec.backupSource.minio.insecureSkipTLSVerify` | `bool` |  |  |  |
| `spec.backupSource.minio.caBundle` | `KubernetesCoreV1ApiSecretKeySelector` |  |  |  |
| `spec.backupSource.minio.caBundle.name` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.backupSource.minio.caBundle.key` | `string` | yes |  |  |
| `spec.backupSource.minio.caBundle.optional` | `bool` |  |  |  |
| `spec.backupSource.minio.forcePathStyle` | `bool` |  |  |  |
| `spec.backupSource.minio.debugTrace` | `bool` |  |  |  |
| `spec.backupSource.minio.retryer` | `KubernetesPerconaMongodbApiMinioRetryer` |  |  |  |
| `spec.backupSource.minio.retryer.numMaxRetries` | `int32` | yes |  |  |
| `spec.backupSource.minio.secure` | `bool` |  |  |  |
| `spec.backupSource.gcs` | `KubernetesPerconaMongodbApiBackupStorageGCSSpec` |  |  |  |
| `spec.backupSource.gcs.bucket` | `string \| valueFrom` | yes |  | GcpGcsBucket (`status.outputs.bucket_name`) |
| `spec.backupSource.gcs.prefix` | `string` |  |  |  |
| `spec.backupSource.gcs.credentialsSecret` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.backupSource.gcs.chunkSize` | `int32` |  |  |  |
| `spec.backupSource.gcs.retryer` | `KubernetesPerconaMongodbApiGCSRetryer` |  |  |  |
| `spec.backupSource.gcs.retryer.backoffInitial` | `int64` | yes |  |  |
| `spec.backupSource.gcs.retryer.backoffMax` | `int64` | yes |  |  |
| `spec.backupSource.gcs.retryer.backoffMultiplier` | `double` | yes |  |  |
| `spec.backupSource.gcs.keyless` | `bool` |  |  |  |
| `spec.backupSource.azure` | `KubernetesPerconaMongodbApiBackupStorageAzureSpec` |  |  |  |
| `spec.backupSource.azure.container` | `string` |  |  |  |
| `spec.backupSource.azure.prefix` | `string` |  |  |  |
| `spec.backupSource.azure.credentialsSecret` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.backupSource.azure.endpointUrl` | `string` |  |  |  |
| `spec.backupSource.oss` | `KubernetesPerconaMongodbApiBackupStorageOSSSpec` |  |  |  |
| `spec.backupSource.oss.bucket` | `string` |  |  |  |
| `spec.backupSource.oss.prefix` | `string` |  |  |  |
| `spec.backupSource.oss.credentialsSecret` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.backupSource.oss.endpointUrl` | `string` |  |  |  |
| `spec.backupSource.oss.region` | `string` |  |  |  |
| `spec.backupSource.oss.connectTimeout` | `string` |  |  |  |
| `spec.backupSource.oss.uploadPartSize` | `int64` |  |  |  |
| `spec.backupSource.oss.maxUploadParts` | `int32` |  |  |  |
| `spec.backupSource.oss.retryer` | `KubernetesPerconaMongodbApiOSSRetryer` |  |  |  |
| `spec.backupSource.oss.retryer.maxAttempts` | `int32` | yes |  |  |
| `spec.backupSource.oss.retryer.maxBackoff` | `string` | yes |  |  |
| `spec.backupSource.oss.retryer.baseDelay` | `string` | yes |  |  |
| `spec.backupSource.oss.serverSideEncryption` | `KubernetesPerconaMongodbApiOSSServerSideEncryption` |  |  |  |
| `spec.backupSource.oss.serverSideEncryption.secretName` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.backupSource.oss.serverSideEncryption.encryptionMethod` | `string` |  |  |  |
| `spec.backupSource.oss.serverSideEncryption.encryptionAlgorithm` | `string` |  |  |  |
| `spec.backupSource.oss.serverSideEncryption.encryptionKeyId` | `string` |  |  |  |
| `spec.backupSource.filesystem` | `KubernetesPerconaMongodbApiBackupStorageFilesystemSpec` |  |  |  |
| `spec.backupSource.filesystem.path` | `string` | yes |  |  |
| `spec.backupSource.oci` | `KubernetesPerconaMongodbApiBackupStorageOCISpec` |  |  |  |
| `spec.backupSource.oci.region` | `string` | yes |  |  |
| `spec.backupSource.oci.namespace` | `string` | yes |  |  |
| `spec.backupSource.oci.bucket` | `string` | yes |  |  |
| `spec.backupSource.oci.prefix` | `string` |  |  |  |
| `spec.backupSource.oci.credentials` | `KubernetesPerconaMongodbApiOCICredentialsSpec` | yes |  |  |
| `spec.backupSource.oci.credentials.type` | `string` |  |  |  |
| `spec.backupSource.oci.credentials.secretName` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.backupSource.oci.retryer` | `KubernetesPerconaMongodbApiOCIRetryerSpec` |  |  |  |
| `spec.backupSource.oci.retryer.maxAttempts` | `int32` | yes |  |  |
| `spec.backupSource.oci.retryer.maxBackoff` | `int64` | yes |  |  |
| `spec.backupSource.oci.serverSideEncryption` | `KubernetesPerconaMongodbApiOCIServerSideEncryptionSpec` |  |  |  |
| `spec.backupSource.oci.serverSideEncryption.kmsKeyID` | `string` |  |  |  |
| `spec.backupSource.oci.serverSideEncryption.secretName` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `spec.backupSource.oci.uploadPartSize` | `int64` |  |  |  |
| `spec.backupSource.oci.maxObjSizeGB` | `double` |  |  |  |
| `spec.backupSource.oci.uploadConcurrency` | `int32` |  |  |  |
| `spec.backupSource.replsetNames` | `[]string` |  |  |  |
| `spec.backupSource.pbmName` | `string` |  |  |  |
| `spec.backupSource.size` | `string` |  |  |  |
| `spec.backupSource.snapshots` | `[]KubernetesPerconaMongodbApiSnapshotInfos` |  |  |  |
| `spec.backupSource.snapshots[].journalSnapshotName` | `string` |  |  |  |
| `spec.backupSource.snapshots[].replsetName` | `string` |  |  |  |
| `spec.backupSource.snapshots[].snapshotName` | `string` |  |  |  |
| `spec.backupSource.pbmPod` | `string` |  |  |  |
| `spec.backupSource.pbmPods` | `map<string, string>` |  |  |  |
| `spec.backupSource.error` | `string` |  |  |  |
| `spec.backupSource.start` | `string` |  |  |  |
| `spec.backupSource.completed` | `string` |  |  |  |
| `spec.backupSource.lastWriteAt` | `string` |  |  |  |
| `spec.backupSource.lastTransition` | `string` |  |  |  |
| `spec.backupSource.latestRestorableTime` | `string` |  |  |  |
| `spec.storageName` | `string` |  |  |  |
| `spec.pitr` | `KubernetesPerconaMongodbApiPITRestoreSpec` |  |  |  |
| `spec.pitr.type` | `string` |  |  |  |
| `spec.pitr.date` | `string` |  |  |  |
| `spec.selective` | `KubernetesPerconaMongodbApiSelectiveRestoreOpts` |  |  |  |
| `spec.selective.withUsersAndRoles` | `bool` |  |  |  |
| `spec.selective.namespaces` | `[]string` |  |  |  |
| `spec.selective.nsFrom` | `string` |  |  |  |
| `spec.selective.nsTo` | `string` |  |  |  |
| `spec.replsetRemapping` | `map<string, string>` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

The namespace the run is created in: the target cluster's, which the
operator requires. A KubernetesNamespace by default; reference the
KubernetesMongodb (its `namespace` output) to put the run beside its
cluster by construction.

- references: KubernetesNamespace (`spec.name`), KubernetesMongodb (`status.outputs.namespace`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.clusterName

`string | valueFrom` · required

The cluster to restore into. A KubernetesMongodb by default (its
`cluster_name`).

- references: KubernetesMongodb (`status.outputs.cluster_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesMongodb, name: <that resource's name>, fieldPath: status.outputs.cluster_name}}

### spec.backupName

`string | valueFrom`

A backup the cluster knows, by its PerconaServerMongoDBBackup name. A
KubernetesMongodbBackup by default (its `backup_name`): declare the
backup and reference it, and the restore starts once that backup is ready
(Percona waits for it, and fails the run if the backup failed). For a
scheduled task's backup, give its name as a value: list them, newest
last, with `kubectl get psmdb-backup -n <namespace>
--sort-by=.status.completed`; they are named after the task and the time.

- references: KubernetesMongodbBackup (`status.outputs.backup_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesMongodbBackup, name: <that resource's name>, fieldPath: status.outputs.backup_name}}

### spec.backupSource

`KubernetesPerconaMongodbApiPerconaServerMongoDBBackupStatus`

A backup's location in storage, for a backup the cluster does not know
(another cluster's, or one taken before a rebuild): its `type`,
`destination` (`s3://bucket/prefix/<time>`, `gs://...`, `azure://...`)
and the storage block to read it with.

### spec.backupSource.type

`string`

The backup's type: `logical`, `physical`, `incremental` or `external`.

### spec.backupSource.state

`string`

A backup's recorded status; a restore ignores it.

### spec.backupSource.waitingReason

`string`

WaitingReason identifies the blocker while State is waiting.

### spec.backupSource.destination

`string`

Where the backup is: `s3://bucket/prefix/<time>`, `gs://...`,
`azure://...`, `oss://...`.

### spec.backupSource.storageName

`string`

The storage it was taken to.

### spec.backupSource.s3

`KubernetesPerconaMongodbApiBackupStorageS3Spec`

The storage to read the backup from, when it is in an S3 bucket.

- rule: Choose how backups authenticate to the bucket: keyless: true to use the pods' workload identity, or credentialsSecret to name a Secret holding keys. Set exactly one.

### spec.backupSource.s3.bucket

`string` · required

The bucket's name.

- rule: {"string":{"minLen":"1"}}

### spec.backupSource.s3.prefix

`string`

A path inside the bucket that backups go under.

### spec.backupSource.s3.region

`string`

The bucket's region.

### spec.backupSource.s3.endpointUrl

`string`

The endpoint of an S3-compatible store (Cloudflare R2's
`https://<account>.r2.cloudflarestorage.com`, a MinIO URL). Unset for
Amazon S3.

### spec.backupSource.s3.credentialsSecret

`string | valueFrom`

A Secret holding keys, under `AWS_ACCESS_KEY_ID` and
`AWS_SECRET_ACCESS_KEY` (and `AWS_SESSION_TOKEN` for temporary keys). A
KubernetesSecret by default. Set it, or `keyless: true` on EKS.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.backupSource.s3.uploadPartSize

`int32`

The size, in bytes, of each multipart upload part.

### spec.backupSource.s3.maxUploadParts

`int32`

The most parts one multipart upload may have.

### spec.backupSource.s3.storageClass

`string`

The S3 storage class objects are written with (`STANDARD`,
`STANDARD_IA`).

### spec.backupSource.s3.insecureSkipTLSVerify

`bool`

Skips TLS verification of the endpoint. Development only.

### spec.backupSource.s3.forcePathStyle

`bool` · optional (explicit presence)

Addresses the bucket by path (`endpoint/bucket`) instead of by host
(`bucket.endpoint`). Many S3-compatible stores need it.

### spec.backupSource.s3.debugLogLevels

`string`

The AWS SDK's debug log levels, comma-separated.

### spec.backupSource.s3.retryer

`KubernetesPerconaMongodbApiS3Retryer`

How PBM retries failed requests.

### spec.backupSource.s3.retryer.numMaxRetries

`int32`

The most retries for one request.

### spec.backupSource.s3.retryer.minRetryDelay

`string`

The shortest wait between retries, as a Go duration (`30ms`).

### spec.backupSource.s3.retryer.maxRetryDelay

`string`

The longest wait between retries, as a Go duration (`5m`).

### spec.backupSource.s3.serverSideEncryption

`KubernetesPerconaMongodbApiS3ServiceSideEncryption`

Server-side encryption: S3-managed keys, a KMS key, or a customer key.

### spec.backupSource.s3.serverSideEncryption.sseAlgorithm

`string`

Server-managed encryption: `AES256` or `aws:kms`.

### spec.backupSource.s3.serverSideEncryption.kmsKeyID

`string`

The KMS key for `aws:kms`. Also read from the `sse` Secret's
`KMS_KEY_ID`.

### spec.backupSource.s3.serverSideEncryption.sseCustomerAlgorithm

`string`

Customer-provided key encryption (SSE-C): `AES256` for Amazon S3.

### spec.backupSource.s3.serverSideEncryption.sseCustomerKey

`string` · sensitive

The SSE-C key, base64-encoded. Prefer the `sse` Secret's
`SSE_CUSTOMER_KEY`, which keeps it out of the object.

### spec.backupSource.s3.keyless

`bool`

Authenticates as the pod's workload identity instead of keys: on EKS,
the IAM role the pod group's KubernetesServiceAccount assumes through
IRSA or EKS Pod Identity (PBM uses the AWS SDK's default credential
chain). Set it instead of `credentialsSecret`; every pod group that runs
the backup agent then needs `serviceAccountName`.

The manifest's own word: the operator spells keyless as a storage with
no `credentialsSecret`, so this field never reaches the object.

### spec.backupSource.minio

`KubernetesPerconaMongodbApiBackupStorageMinioSpec`

The storage to read the backup from, when it is in a MinIO bucket.

### spec.backupSource.minio.bucket

`string`

The bucket's name.

### spec.backupSource.minio.prefix

`string`

A path inside the bucket that backups go under.

### spec.backupSource.minio.region

`string`

The bucket's region.

### spec.backupSource.minio.endpointUrl

`string`

The store's endpoint, without a scheme (`minio.example.com:9000`).

### spec.backupSource.minio.credentialsSecret

`string | valueFrom`

A Secret holding keys, under `AWS_ACCESS_KEY_ID` and
`AWS_SECRET_ACCESS_KEY`. A KubernetesSecret by default.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.backupSource.minio.partSize

`int64`

The size, in bytes, of each upload part.

### spec.backupSource.minio.insecureSkipTLSVerify

`bool`

Skips TLS verification of the endpoint. Development only.

### spec.backupSource.minio.caBundle

`KubernetesCoreV1ApiSecretKeySelector`

A Secret key holding the CA bundle that signs the endpoint's certificate.

### spec.backupSource.minio.caBundle.name

`string | valueFrom` · required

`name` of the referent. This field is effectively required, but due to
backwards compatibility is allowed to be empty. Instances of this type with
an empty value here are almost certainly wrong. More info:
https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names

Defaults to a KubernetesSecret reference (its secret_name output); pass the
literal name with `value:` for one Planton does not manage.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.backupSource.minio.caBundle.key

`string` · required

The key of the secret to select from.  Must be a valid secret key.

- rule: {"string":{"minLen":"1"}}

### spec.backupSource.minio.caBundle.optional

`bool` · optional (explicit presence)

Specify whether the Secret or its key must be defined.

### spec.backupSource.minio.forcePathStyle

`bool` · optional (explicit presence)

Addresses the bucket by path instead of by host.

### spec.backupSource.minio.debugTrace

`bool`

Logs every request the client makes.

### spec.backupSource.minio.retryer

`KubernetesPerconaMongodbApiMinioRetryer`

How PBM retries failed requests.

### spec.backupSource.minio.retryer.numMaxRetries

`int32` · required · optional (explicit presence)

The most retries for one request.

- rule: {"required":true}

### spec.backupSource.minio.secure

`bool`

Connects over TLS.

### spec.backupSource.gcs

`KubernetesPerconaMongodbApiBackupStorageGCSSpec`

The storage to read the backup from, when it is in a Google Cloud Storage
bucket.

- rule: Choose how backups authenticate to the bucket: keyless: true to use the pods' workload identity, or credentialsSecret to name a Secret holding keys. Set exactly one.

### spec.backupSource.gcs.bucket

`string | valueFrom` · required

The bucket's name. A GcpGcsBucket by default, through its `bucket_name`
output, so the storage follows the bucket the same resource set declares;
a literal names a bucket outside the catalog.

- references: GcpGcsBucket (`status.outputs.bucket_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: GcpGcsBucket, name: <that resource's name>, fieldPath: status.outputs.bucket_name}}

### spec.backupSource.gcs.prefix

`string`

A path inside the bucket that backups go under.

### spec.backupSource.gcs.credentialsSecret

`string | valueFrom`

A Secret holding a service account key, under the keys `GCS_CLIENT_EMAIL`
and `GCS_PRIVATE_KEY`. A KubernetesSecret by default. Set it, or
`keyless: true`.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.backupSource.gcs.chunkSize

`int32`

The size, in bytes, of each upload chunk.

### spec.backupSource.gcs.retryer

`KubernetesPerconaMongodbApiGCSRetryer`

How PBM retries failed requests.

### spec.backupSource.gcs.retryer.backoffInitial

`int64` · required · optional (explicit presence)

The first wait, in nanoseconds.

- rule: {"required":true}

### spec.backupSource.gcs.retryer.backoffMax

`int64` · required · optional (explicit presence)

The longest wait, in nanoseconds.

- rule: {"required":true}

### spec.backupSource.gcs.retryer.backoffMultiplier

`double` · required · optional (explicit presence)

How much each wait grows over the last.

- rule: {"required":true}

### spec.backupSource.gcs.keyless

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

### spec.backupSource.azure

`KubernetesPerconaMongodbApiBackupStorageAzureSpec`

The storage to read the backup from, when it is in an Azure container.

### spec.backupSource.azure.container

`string`

The container's name.

### spec.backupSource.azure.prefix

`string`

A path inside the container that backups go under.

### spec.backupSource.azure.credentialsSecret

`string | valueFrom` · required

A Secret holding `AZURE_STORAGE_ACCOUNT_NAME` and
`AZURE_STORAGE_ACCOUNT_KEY` (or `AZURE_STORAGE_CONNECTION_STRING`). A
KubernetesSecret by default.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.backupSource.azure.endpointUrl

`string`

The Blob service endpoint, for a sovereign cloud or an emulator. Unset
for Azure's public cloud.

### spec.backupSource.oss

`KubernetesPerconaMongodbApiBackupStorageOSSSpec`

The storage to read the backup from, when it is in an OSS bucket.

### spec.backupSource.oss.bucket

`string`

The bucket's name.

### spec.backupSource.oss.prefix

`string`

A path inside the bucket that backups go under.

### spec.backupSource.oss.credentialsSecret

`string | valueFrom` · required

A Secret holding `ALIBABA_ACCESS_KEY_ID` and `ALIBABA_ACCESS_KEY_SECRET`.
A KubernetesSecret by default.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.backupSource.oss.endpointUrl

`string`

The OSS endpoint for the bucket's region.

### spec.backupSource.oss.region

`string`

The bucket's region.

### spec.backupSource.oss.connectTimeout

`string`

How long a connection may take, as a Go duration.

### spec.backupSource.oss.uploadPartSize

`int64`

The size, in bytes, of each upload part.

### spec.backupSource.oss.maxUploadParts

`int32`

The most parts one upload may have.

### spec.backupSource.oss.retryer

`KubernetesPerconaMongodbApiOSSRetryer`

How PBM retries failed requests.

### spec.backupSource.oss.retryer.maxAttempts

`int32` · required · optional (explicit presence)

The most attempts for one request.

- rule: {"required":true}

### spec.backupSource.oss.retryer.maxBackoff

`string` · required

The longest wait between attempts, as a Go duration.

- rule: {"string":{"minLen":"1"}}

### spec.backupSource.oss.retryer.baseDelay

`string` · required

The first wait, as a Go duration.

- rule: {"string":{"minLen":"1"}}

### spec.backupSource.oss.serverSideEncryption

`KubernetesPerconaMongodbApiOSSServerSideEncryption`

How OSS encrypts the backup objects.

### spec.backupSource.oss.serverSideEncryption.secretName

`string | valueFrom`

A Secret holding the encryption key settings. A KubernetesSecret by
default.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.backupSource.oss.serverSideEncryption.encryptionMethod

`string`

The server-side encryption method.

### spec.backupSource.oss.serverSideEncryption.encryptionAlgorithm

`string`

The encryption algorithm.

### spec.backupSource.oss.serverSideEncryption.encryptionKeyId

`string`

The KMS key.

### spec.backupSource.filesystem

`KubernetesPerconaMongodbApiBackupStorageFilesystemSpec`

The storage to read the backup from, when it is in a shared filesystem.

### spec.backupSource.filesystem.path

`string` · required

The path, inside the agent container, of a volume every agent shares
(mount it with `backup.volumeMounts`).

- rule: {"string":{"minLen":"1"}}

### spec.backupSource.oci

`KubernetesPerconaMongodbApiBackupStorageOCISpec`

The storage to read the backup from, when it is in an OCI bucket.

### spec.backupSource.oci.region

`string` · required

The bucket's region (`us-ashburn-1`).

- rule: {"string":{"minLen":"1"}}

### spec.backupSource.oci.namespace

`string` · required

The tenancy's Object Storage namespace.

- rule: {"string":{"minLen":"1"}}

### spec.backupSource.oci.bucket

`string` · required

The bucket's name.

- rule: {"string":{"minLen":"1"}}

### spec.backupSource.oci.prefix

`string`

A path inside the bucket that backups go under.

### spec.backupSource.oci.credentials

`KubernetesPerconaMongodbApiOCICredentialsSpec` · required

How PBM authenticates.

- rule: {"required":true}
- rule: A userPrincipal credential reads the API key from a Secret: set secretName.

### spec.backupSource.oci.credentials.type

`string`

`okeWorkloadIdentity` (keyless on OKE: the pod group's ServiceAccount),
`instancePrincipal` (the node's identity) or `userPrincipal` (an API key
in `secretName`).

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["userPrincipal","instancePrincipal","okeWorkloadIdentity"]}}

### spec.backupSource.oci.credentials.secretName

`string | valueFrom`

For `userPrincipal`: a Secret holding `OCI_TENANCY`, `OCI_USER`,
`OCI_FINGERPRINT`, `OCI_PRIVATE_KEY` and optionally
`OCI_PRIVATE_KEY_PASSPHRASE`. A KubernetesSecret by default.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.backupSource.oci.retryer

`KubernetesPerconaMongodbApiOCIRetryerSpec`

How PBM retries failed requests.

### spec.backupSource.oci.retryer.maxAttempts

`int32` · required · optional (explicit presence)

Total attempts including the first; 0 uses PBM's default and 1 disables
retries.

- rule: {"required":true}

### spec.backupSource.oci.retryer.maxBackoff

`int64` · required · optional (explicit presence)

The longest wait between attempts, in nanoseconds; 0 uses PBM's default.

- rule: {"required":true}

### spec.backupSource.oci.serverSideEncryption

`KubernetesPerconaMongodbApiOCIServerSideEncryptionSpec`

How the bucket encrypts the backup objects.

### spec.backupSource.oci.serverSideEncryption.kmsKeyID

`string`

A Vault key that encrypts the objects.

### spec.backupSource.oci.serverSideEncryption.secretName

`string | valueFrom`

A Secret holding a customer-provided key under `OCI_SSE_CUSTOMER_KEY`. A
KubernetesSecret by default.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### spec.backupSource.oci.uploadPartSize

`int64`

The size, in bytes, of each upload part.

### spec.backupSource.oci.maxObjSizeGB

`double` · optional (explicit presence)

The largest object PBM writes, in GB.

### spec.backupSource.oci.uploadConcurrency

`int32`

Parts uploaded in parallel. The OCI SDK advises against raising it: it
can cause 409 responses or timeouts.

### spec.backupSource.replsetNames

`[]string`

A backup's recorded status; a restore ignores it.

### spec.backupSource.pbmName

`string`

A backup's recorded status; a restore ignores it.

### spec.backupSource.size

`string`

A backup's recorded status; a restore ignores it.

### spec.backupSource.snapshots

`[]KubernetesPerconaMongodbApiSnapshotInfos`

A backup's recorded status; a restore ignores it.

### spec.backupSource.snapshots[].journalSnapshotName

`string`

The journal volume's snapshot.

### spec.backupSource.snapshots[].replsetName

`string`

The replica set it belongs to.

### spec.backupSource.snapshots[].snapshotName

`string`

The data volume's snapshot.

### spec.backupSource.pbmPod

`string`

Deprecated: Use PBMPods instead

### spec.backupSource.pbmPods

`map<string, string>`

A backup's recorded status; a restore ignores it.

### spec.backupSource.error

`string`

A backup's recorded status; a restore ignores it.

### spec.backupSource.start

`string` · optional (explicit presence)

A backup's recorded status; a restore ignores it.

### spec.backupSource.completed

`string` · optional (explicit presence)

A backup's recorded status; a restore ignores it.

### spec.backupSource.lastWriteAt

`string` · optional (explicit presence)

A backup's recorded status; a restore ignores it.

### spec.backupSource.lastTransition

`string` · optional (explicit presence)

A backup's recorded status; a restore ignores it.

### spec.backupSource.latestRestorableTime

`string` · optional (explicit presence)

A backup's recorded status; a restore ignores it.

### spec.storageName

`string`

The storage, among the cluster's `backup.storages`, to read
`backupSource` from.

### spec.pitr

`KubernetesPerconaMongodbApiPITRestoreSpec`

Replays the oplog after the backup: to a `date` or to the `latest` chunk.
Needs point-in-time recovery on when the backup was taken.

- rule: With type date, set date as YYYY-MM-DD HH:MM:SS (UTC).
- rule: type latest replays every chunk there is; leave date unset.

### spec.pitr.type

`string`

`date` (replay up to `date`) or `latest` (replay every chunk).

### spec.pitr.date

`string` · optional (explicit presence)

The moment to stop at, in UTC: `YYYY-MM-DD HH:MM:SS`.

### spec.selective

`KubernetesPerconaMongodbApiSelectiveRestoreOpts`

Restores only some namespaces, optionally renaming one. Works only with a
logical backup: the operator refuses it for a physical or incremental
one.

- rule: Set nsFrom and nsTo together, and to different namespaces.

### spec.selective.withUsersAndRoles

`bool`

Restores the users and roles defined in the restored databases.

### spec.selective.namespaces

`[]string`

The namespaces to restore (`db.collection`, or `db.*`).

### spec.selective.nsFrom

`string`

A namespace to restore under another name.

### spec.selective.nsTo

`string`

The name `nsFrom` is restored as.

### spec.replsetRemapping

`map<string, string>`

Maps the backup's replica set names to the cluster's, when they differ.

## Validation Rules

- `restore.source`: Name what to restore: backupName (a backup the cluster knows) or backupSource (a backup's location in storage).

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesMongodbRestore, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.restore_name` | `string` | The PerconaServerMongoDBRestore object of this declaration: `<name>-<8 hex of the spec>`. Its `status.state` is the run's outcome (`ready` or `error`): `kubectl get perconaservermongodbrestore <this> -n <namespace>`. |
| `status.outputs.namespace` | `string` | The namespace the run is in: the target cluster's. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.namespace` | KubernetesMongodb | `status.outputs.namespace` |
| `spec.clusterName` | KubernetesMongodb | `status.outputs.cluster_name` |
| `spec.backupName` | KubernetesMongodbBackup | `status.outputs.backup_name` |
| `spec.backupSource.s3.credentialsSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backupSource.minio.credentialsSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backupSource.minio.caBundle.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backupSource.gcs.bucket` | GcpGcsBucket | `status.outputs.bucket_name` |
| `spec.backupSource.gcs.credentialsSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backupSource.azure.credentialsSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backupSource.oss.credentialsSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backupSource.oss.serverSideEncryption.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backupSource.oci.credentials.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backupSource.oci.serverSideEncryption.secretName` | KubernetesSecret | `status.outputs.secret_name` |

## See Also

- [Overview](../README.md)
