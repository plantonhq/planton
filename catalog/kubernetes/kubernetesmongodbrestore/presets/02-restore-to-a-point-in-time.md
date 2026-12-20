# Restore to a Point in Time

Rebuilds a database in a fresh cluster from another cluster's backup, rolled forward to a chosen second: the disaster-recovery shape when the original cluster is gone, or a copy of production as it was before an incident.

## When to Use

- The source cluster is gone, or you want its data elsewhere.
- You need the data as of a moment between backups (point-in-time recovery was on).

## How It Works

The target cluster, `prod-mongo-dr`, declares the same storage as the source. The run locates the backup by its destination in that storage, restores it, then replays the archived oplog up to `pitr.date`.

## Key Configuration Choices

- **`backupSource` instead of `backupName`.** The target never took this backup, so it is located in storage: its type and destination.
- **`pitr.type: date`.** Replays the oplog up to the moment given, in UTC. `latest` replays every archived chunk.
- **Credentials.** Restored data carries the source's users and passwords, so the target should run with the source's system users Secret (`secrets.users`).

## Prerequisites

- The `prod-mongo-dr` KubernetesMongodb, ready, declaring the source's storage under the name `gcs` (keyless or keyed, as the source did).

## Placeholders to Replace

| Placeholder | Description |
|---|---|
| `<backups-bucket>` | The bucket the source backed up to. |
| `<backup-time>` | The backup's folder, from the source backup's `status.destination`. |
| `pitr.date` | The moment to restore to, in UTC (`YYYY-MM-DD HH:MM:SS`). |
