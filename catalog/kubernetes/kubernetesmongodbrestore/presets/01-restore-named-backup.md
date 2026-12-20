# Restore a Named Backup

Restores one of the cluster's own backups into it, by the backup's name: the undo for a bad migration or a dropped collection.

## When to Use

- The cluster is running and took the backup itself (a scheduled task or an on-demand backup).
- You want the cluster back at the moment that backup finished.

## How It Works

The operator reads the backup from the storage it was taken to and replays it into the running cluster. The run is named after this resource plus a hash of its spec, so applying the same spec again does nothing, and changing `backupName` starts a new run. The outcome is the run's `status.state`: `kubectl get psmdb-restore -n prod-mongo`.

## Key Configuration Choices

- **`backupName`.** A PerconaServerMongoDBBackup's name. List them with `kubectl get psmdb-backup -n prod-mongo`.
- **Both references onto the cluster.** The namespace and the cluster name come from the KubernetesMongodb, so the run lands beside it.

## Prerequisites

- The `prod-mongo` KubernetesMongodb, ready, with the backup's storage still declared in its `backup.storages`.

## Placeholders to Replace

| Placeholder | Description |
|---|---|
| `<backup-name>` | The backup to restore. |
