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
new run. The outcome is the object's `status.state`: `ready`, or `error` or
`rejected` with the operator's reason in `status.error`. The kind declares
that outcome, so an infra job that applies the restore waits for it and
ends with it; applied with no such runner, read it with `kubectl get
perconaservermongodbrestore -n <namespace>`.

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
| `spec.backupSource` | [`KubernetesPerconaMongodbApiPerconaServerMongoDBBackupStatus`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPerconaServerMongoDBBackupStatus.md) |  |  |  |
| `spec.storageName` | `string` |  |  |  |
| `spec.pitr` | [`KubernetesPerconaMongodbApiPITRestoreSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPITRestoreSpec.md) |  |  |  |
| `spec.selective` | [`KubernetesPerconaMongodbApiSelectiveRestoreOpts`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiSelectiveRestoreOpts.md) |  |  |  |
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

[`KubernetesPerconaMongodbApiPerconaServerMongoDBBackupStatus`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPerconaServerMongoDBBackupStatus.md)

A backup's location in storage, for a backup the cluster does not know
(another cluster's, or one taken before a rebuild): its `type`,
`destination` (`s3://bucket/prefix/<time>`, `gs://...`, `azure://...`)
and the storage block to read it with.

Its fields are described once, on the [KubernetesPerconaMongodbApiPerconaServerMongoDBBackupStatus](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPerconaServerMongoDBBackupStatus.md) page.

### spec.storageName

`string`

The storage, among the cluster's `backup.storages`, to read
`backupSource` from.

### spec.pitr

[`KubernetesPerconaMongodbApiPITRestoreSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPITRestoreSpec.md)

Replays the oplog after the backup: to a `date` or to the `latest` chunk.
Needs point-in-time recovery on when the backup was taken.

Its fields are described once, on the [KubernetesPerconaMongodbApiPITRestoreSpec](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPITRestoreSpec.md) page.

- rule: With type date, set date as YYYY-MM-DD HH:MM:SS (UTC).
- rule: type latest replays every chunk there is; leave date unset.

### spec.selective

[`KubernetesPerconaMongodbApiSelectiveRestoreOpts`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiSelectiveRestoreOpts.md)

Restores only some namespaces, optionally renaming one. Works only with a
logical backup: the operator refuses it for a physical or incremental
one.

Its fields are described once, on the [KubernetesPerconaMongodbApiSelectiveRestoreOpts](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiSelectiveRestoreOpts.md) page.

- rule: Set nsFrom and nsTo together, and to different namespaces.

### spec.replsetRemapping

`map<string, string>`

Maps the backup's replica set names to the cluster's, when they differ.

## Validation Rules

- `restore.source`: Name what to restore: backupName (a backup the cluster knows) or backupSource (a backup's location in storage).

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesMongodbRestore, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.restore_name` | `string` | The PerconaServerMongoDBRestore object of this declaration: `<name>-<8 hex of the spec>`. Its `status.state` is the run's outcome (`ready`, or `error` or `rejected` with the reason in `status.error`): `kubectl get perconaservermongodbrestore <this> -n <namespace>`. |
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
