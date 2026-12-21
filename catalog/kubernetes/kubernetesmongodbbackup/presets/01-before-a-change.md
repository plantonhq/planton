# Backup Before a Change

One backup of the cluster, taken now: the safety net before a schema migration, an upgrade or a bulk data fix.

## When to Use

- You are about to change the data or the cluster and want a restore point taken at that moment, not last night.
- The cluster already declares a backup storage (`backup.storages`).

## How It Works

Percona Backup for MongoDB takes a logical backup (a portable dump) into the cluster's `gcs` storage. The backup is an object named `before-schema-v2`, beside the cluster. The apply returns once the operator has the backup; its outcome is the object's status:

```bash
kubectl get psmdb-backup before-schema-v2 -n prod-mongo
```

`ready` means the data is in storage (the `DESTINATION` column says where); `error` carries the reason. To undo the change, declare a `KubernetesMongodbRestore` whose `backupName` references this backup: Percona starts the restore only once the backup is ready.

## Key Configuration Choices

- **`type: logical`.** Restorable into another MongoDB version or topology. For large data, `physical` is faster to take and restore.
- **No finalizer.** Deleting this resource later keeps the data in storage.

## Prerequisites

- The `prod-mongo` KubernetesMongodb, ready, with a backup storage named `gcs`.

## Placeholders to Replace

None: the storage name `gcs` must match one of the cluster's `backup.storages`.
