# Kubernetes MongoDB Backup

Takes one backup of a Percona Server for MongoDB cluster (a `KubernetesMongodb`) at the moment it is declared: the `psmdb.percona.com/v1` PerconaServerMongoDBBackup custom resource, field for field, at operator 1.24.0. The backup before a schema migration, an upgrade or a bulk data fix; nightly backups are the cluster's own `backup.tasks`.

## A backup is taken once, under its own name

The object is named exactly as this resource, and that name is what a `KubernetesMongodbRestore` references (`backupName`). The operator takes the backup once and never reads its spec again, so changing the spec replaces the object: the old one goes first (its finalizers decide whether its data goes with it), then a new backup is taken under the same name. Changing only `finalizers` applies in place. A restore that references the backup never runs again because the backup was taken again.

The apply does not wait for the backup. Its outcome is the object's status, `ready` with the destination in storage, or `error` with the operator's reason:

```bash
kubectl get psmdb-backup <name> -n <namespace>
```

A `KubernetesMongodbRestore` that references the backup waits for it on its own: Percona starts the restore once the backup is ready, and fails it if the backup failed.

## Essential settings

| Setting | What it decides |
|---|---|
| `clusterName` | The cluster to back up (a KubernetesMongodb reference). |
| `storageName` | Which of the cluster's `backup.storages` to write to. |
| `type` | `logical` (the default: a portable dump), `physical` (the data files, faster for large data), `incremental-base` and `incremental`, or `external` (tech preview upstream: volume snapshots). |

`finalizers` decides what deleting the backup does to its data; `compressionType` and `compressionLevel` the compression; `startingDeadlineSeconds` how long it may wait to start.

## Deleting a backup

Unset `finalizers` (the default), deleting the resource deletes only the backup object: the data stays in storage, and a restore can still read it by its location (`backupSource`). With `percona.com/delete-backup`, the operator deletes the data too. The operator deletes data only for a backup that is ready (or canceled), never an incremental backup, and not the newest backup point-in-time recovery builds on while that is on. It must be running for any backup to be deleted.

## Rules checked before anything is created

- A backup names its storage (`storageName`), unless it is `external`.
- An `external` backup names its `volumeSnapshotClass`, and only an `external` backup takes one.
- An `incremental` backup refuses `percona.com/delete-backup`: the operator never deletes one.

## Outputs

| Output | Description |
|---|---|
| `backup_name` | The backup's object name, the resource's name: what a restore references. |
| `namespace` | The backup's namespace, its cluster's. |

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
