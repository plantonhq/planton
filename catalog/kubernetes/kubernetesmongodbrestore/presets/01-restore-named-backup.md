# Restore a Named Backup

Restores one of the cluster's own backups into it, by reference to the backup: the undo for a bad migration or a dropped collection.

## When to Use

- You took a backup before a change (a `KubernetesMongodbBackup`) and the change went wrong.
- The cluster is running and the backup's storage is still declared in its `backup.storages`.

## How It Works

The operator reads the backup from the storage it was taken to and replays it into the running cluster. `backupName` references the `before-schema-v2` KubernetesMongodbBackup, so the run starts only once that backup is ready (Percona waits for it, and fails the run if the backup failed). The run is named after this resource plus a hash of its spec, so applying the same spec again does nothing, and pointing at another backup starts a new run. The outcome is the run's `status.state`: `kubectl get psmdb-restore -n prod-mongo`.

## Key Configuration Choices

- **`backupName` as a reference.** The backup keeps its own name when it is taken again, so this restore never runs again because the backup changed. For a backup a scheduled task took, write its name as `value:` (list them with `kubectl get psmdb-backup -n prod-mongo`).
- **Both references onto the cluster.** The namespace and the cluster name come from the KubernetesMongodb, so the run lands beside it.

## Prerequisites

- The `prod-mongo` KubernetesMongodb, ready, with the backup's storage still declared in its `backup.storages`.
- The `before-schema-v2` KubernetesMongodbBackup.

## Placeholders to Replace

None: rename `before-schema-v2` to your backup's resource name.
