# KubernetesMongodbClusterSync Guide

The judgment this guide carries: a live migration trades a long, online copy for a short cutover, and the moments that decide whether it goes well are when you finalize and when you delete.

## A live migration, or a restore

Use a ClusterSync to move a running MongoDB (self-run, on another operator, on another platform) onto a catalog cluster while the application keeps writing to the source. The application stops only for the cutover, and the source stays untouched throughout, so walking away before the cutover costs nothing on the source side.

Use a [KubernetesMongodbRestore](../kubernetesmongodbrestore/GUIDE.md) instead when the source already writes Percona Backup for MongoDB backups to storage the target can read, and an outage from the backup's moment (or the point-in-time moment) to the restore's end is acceptable. A restore needs no network path from the target to the source; a sync needs the target's PCSM pods to reach the source's members for the whole copy.

## The migration, step by step

1. **The target:** a KubernetesMongodb, its apply finished (it waits for the cluster to report ready). Give it the backup storage and tasks it will keep after the move; backups simply wait while the sync holds it.
2. **The source's credentials:** a KubernetesSecret holding the source user's `username` and `password`, referenced by `source.credentialsSecret`. The source's address is `source.uri` without credentials; when the source is itself a catalog KubernetesMongodb, reference its `connection_uri`.
3. **The sync:** the ClusterSync in the target's namespace, `mode: running`. Leave out what must not move (`excludeNamespaces`) before the first apply, since the list is read when the sync starts.
4. **Wait for the copy to follow.** The initial copy takes as long as the data takes; the sync then follows the source's changes, and `status.lagTimeSeconds` says how far behind it is.
5. **The cutover**, in the field's own order (`mode`): stop the application's writes to the source, wait for the lag to reach 0, set `mode: finalized`, then point the application at the target. Finalizing builds the indexes and ends the sync, and it is one-way.
6. **Retire the sync:** remove the resource from the chart, and drop the `clustersync-<name>` user the operator left on the target.

`mode: paused` holds the sync without losing its place: use it to hold the copy steady during a window, never as the cutover itself.

## Deleting is the abort before finalizing, cleanup after

Before `finalized`, deleting the resource is how you abort: the sync stops, the source is untouched, and the target keeps the partial copy, without the indexes only finalizing builds. Declaring a sync again starts a fresh copy; a fresh target cluster is the clean second attempt, with nothing left over from the first. After `finalized`, deleting changes no data; it is the last step of the migration.

## Conventions and gotchas

- **The target is busy while the sync holds it.** Scheduled backups wait, a KubernetesMongodbBackup waits, and a KubernetesMongodbRestore into the target is blocked until the sync is finalized or deleted. Take the first backup of the migrated cluster right after the cutover.
- **One sync per target at a time.** The sync holds a lease on its target cluster, and a second sync declared against the same target waits until the first is finalized or deleted. Migrate two sources into one cluster one after the other.
- **One PCSM pod runs** when `size` is blank or 0. **More than one** (`size` above 1) forms an active and standby pair with a leader lease on the target and a disruption budget, so a node drain during a long copy does not stop it.
- **The target's `crVersion`** must be 1.24.0 for PCSM's TLS to the target, its probes and its default spreading.

## On the diagram

The sync draws as its own node with an edge to the target cluster, an edge to the KubernetesSecret holding the source's credentials, and, when the source is a catalog cluster, an edge to it. Once the sync is retired the diagram shows only the target, which is the picture after the migration.

## Pairs well with

- [KubernetesMongodb](../kubernetesmongodb/GUIDE.md) — the target, and the source when it is a catalog cluster.
- KubernetesSecret — the source user's credentials.
- [KubernetesMongodbBackup](../kubernetesmongodbbackup/GUIDE.md) — the first backup of the migrated cluster, declared right after the cutover.
