# KubernetesMongodbBackup

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

KubernetesMongodbBackupSpec takes one backup of a Percona Server for
MongoDB cluster at the moment it is declared: the psmdb.percona.com/v1
PerconaServerMongoDBBackup custom resource, field for field, as Percona's
sample `deploy/backup/backup.yaml` shows it. Use it for a backup at a time
you choose (before a schema migration, before an upgrade); nightly backups
are the cluster's own `backup.tasks`.

The backup is an object named exactly as this resource, and that name is
what a KubernetesMongodbRestore's `backupName` references. The operator
takes the backup once and never reads its spec again, so a changed spec
replaces the object: the old one is deleted first (its finalizers decide
whether its data goes with it), then the new one takes a new backup under
the same name. A change to `finalizers` alone is applied in place.

The module's apply does not wait for the backup: its outcome is the
object's `status.state`, `ready` (with the destination in storage), or
`error` or `canceled` (with the operator's reason in `status.error`). The
kind declares that outcome, so an infra job that applies the backup waits
for it and ends with it, and a change composed after the backup starts
only once the backup is ready. A failed backup is never taken again under
its name: change the spec, or declare a new backup. Applied with no such
runner, read the outcome with:

  kubectl get psmdb-backup <name> -n <namespace>

A KubernetesMongodbRestore that references the backup waits for it on its
own: Percona's restore starts only once its backup is ready, and fails if
the backup failed. The cluster must be ready first, which the
KubernetesMongodb apply already waits for.

## Example

```yaml
# Full-surface manifest for the offline module proofs: every setting of a
# PerconaServerMongoDBBackup, with the delete finalizer. An external (volume
# snapshot) backup is the one type that takes volumeSnapshotClass.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesMongodbBackup
metadata:
  name: test-backup
spec:
  namespace:
    value: test-mongodb-ns
  finalizers:
    - percona.com/delete-backup
  clusterName:
    value: test-mongodb
  storageName: gcs
  compressionType: zstd
  compressionLevel: 3
  type: external
  volumeSnapshotClass: csi-snapclass
  startingDeadlineSeconds: 300
```

## Essential Settings

The settings most deployments decide. Every other setting is listed under Spec Fields, typed and validated the same way.

| Path | Type | Default | What it is |
|---|---|---|---|
| `spec.clusterName` | `string \| valueFrom` |  | The cluster to back up. |
| `spec.storageName` | `string` |  | The storage to write to: a key of the cluster's `backup.storages` (its bucket, prefix and credentials come from there). |
| `spec.type` | `string` |  | What the backup copies: - `logical` (the operator's default when unset): a portable dump of the data, restorable into another MongoDB version or topology; - `physical`: a copy of the data files, faster to take and restore for large data; - `incremental-base`, then `incremental`: a physical base and the changes since it; - `external`: tech preview upstream, not for production. |

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`), KubernetesMongodb (`status.outputs.namespace`) |
| `spec.finalizers` | `[]string` |  |  |  |
| `spec.clusterName` | `string \| valueFrom` | yes |  | KubernetesMongodb (`status.outputs.cluster_name`) |
| `spec.storageName` | `string` |  |  |  |
| `spec.compressionType` | `string` |  |  |  |
| `spec.compressionLevel` | `int32` |  |  |  |
| `spec.type` | `string` |  |  |  |
| `spec.volumeSnapshotClass` | `string` |  |  |  |
| `spec.startingDeadlineSeconds` | `int64` |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

The namespace the backup is created in: its cluster's, which the
operator requires. A KubernetesNamespace by default; reference the
KubernetesMongodb (its `namespace` output) to put the backup beside its
cluster by construction.

- references: KubernetesNamespace (`spec.name`), KubernetesMongodb (`status.outputs.namespace`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.finalizers

`[]string`

What deleting this backup does to its data. Unset (the default), the
data stays in storage when the resource is deleted or replaced: only the
backup object goes, and a KubernetesMongodbRestore can still restore the
data by its location (`backupSource`). The one choice:

  - `percona.com/delete-backup`: the operator deletes the backup from
    storage when the object is deleted. Only for a backup that is safe to
    lose.

Facts that decide when the data really goes:

  - the operator deletes data only for a backup that is `ready` or
    `canceled`, so deleting or changing a backup that is still running
    cancels it and leaves what it wrote;
  - with the finalizer, changing a ready backup's spec deletes its data
    before the new backup exists (the object is replaced under one
    name); declare a new backup instead when the old one must stay until
    the new one is safe;
  - the operator never deletes an incremental backup;
  - with the cluster's point-in-time recovery on, Percona Backup for
    MongoDB refuses to delete the newest backup the oplog builds on, so
    the object waits in deletion until a newer backup exists or
    point-in-time recovery is turned off;
  - the operator must be running for any backup to be deleted, because it
    also releases a lock it adds to every backup. In an infra chart that
    holds the KubernetesPerconaMongoOperator, the chart creates the
    operator first and removes it last; an operator outside the chart
    must outlive its backups.

Adding or removing the finalizer changes the backup in place; it never
takes a new backup.

- rule: {"repeated":{"unique":true,"items":{"string":{"in":["percona.com/delete-backup"]}}}}

### spec.clusterName

`string | valueFrom` · required

The cluster to back up. A KubernetesMongodb by default (its
`cluster_name`).

- references: KubernetesMongodb (`status.outputs.cluster_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesMongodb, name: <that resource's name>, fieldPath: status.outputs.cluster_name}}

### spec.storageName

`string`

The storage to write to: a key of the cluster's `backup.storages` (its
bucket, prefix and credentials come from there). Required for every type
but `external`.

### spec.compressionType

`string`

The compression: `gzip` (the operator's default when unset), `pgzip`,
`snappy`, `lz4`, `s2`, `zstd` or `none`.

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["none","gzip","pgzip","snappy","lz4","s2","zstd"]}}

### spec.compressionLevel

`int32` · optional (explicit presence)

The compression level, in the range the chosen compression accepts.

### spec.type

`string`

What the backup copies:

  - `logical` (the operator's default when unset): a portable dump of the
    data, restorable into another MongoDB version or topology;
  - `physical`: a copy of the data files, faster to take and restore for
    large data;
  - `incremental-base`, then `incremental`: a physical base and the
    changes since it;
  - `external`: tech preview upstream, not for production. Snapshots of
    the data volumes through `volumeSnapshotClass`.

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["logical","physical","external","incremental","incremental-base"]}}

### spec.volumeSnapshotClass

`string` · optional (explicit presence)

Tech preview upstream, not for production. For `type: external` only:
the VolumeSnapshotClass the data volumes' snapshots use.

### spec.startingDeadlineSeconds

`int64` · optional (explicit presence)

How many seconds the backup may wait to start (for another backup or
restore to finish) before it fails. 120 when unset.

- rule: {"int64":{"gte":"1"}}

## Validation Rules

- `backup.storage_named`: Name the storage to write to: storageName, one of the cluster's backup.storages. Only an external (volume snapshot) backup goes without one.
- `backup.external_needs_snapshot_class`: An external backup snapshots the data volumes: set volumeSnapshotClass to the VolumeSnapshotClass the snapshots use.
- `backup.snapshot_class_needs_external`: volumeSnapshotClass is read only by an external (volume snapshot) backup. Set type: external, or remove volumeSnapshotClass.
- `backup.incremental_never_deleted`: The operator never deletes an incremental backup from storage, so percona.com/delete-backup would leave the data while the manifest says it goes. Remove the finalizer, or take an incremental-base or another type.

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesMongodbBackup, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.backup_name` | `string` | The PerconaServerMongoDBBackup object, named exactly as this resource: the name a KubernetesMongodbRestore's `backupName` references. It stays the same when the backup's spec changes, so a restore pointing at it never starts a new run because the backup was taken again. The backup's state, destination and any error are the object's status: `kubectl get psmdb-backup <this> -n <namespace>`. |
| `status.outputs.namespace` | `string` | The namespace the backup is in: its cluster's. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.namespace` | KubernetesMongodb | `status.outputs.namespace` |
| `spec.clusterName` | KubernetesMongodb | `status.outputs.cluster_name` |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| KubernetesMongodbRestore | `spec.backupName` | `status.outputs.backup_name` |

## See Also

- [Overview](../README.md)
