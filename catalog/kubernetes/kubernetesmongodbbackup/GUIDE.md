# KubernetesMongodbBackup Guide

The judgment this guide carries: a backup declared as a resource is the restore point taken at a moment you choose, and the two decisions that matter are whether its data outlives the resource and how a change reaches the backup.

## A declared backup or the cluster's schedule

Nightly backups and their retention are the cluster's own `backup.tasks` on the [KubernetesMongodb](../kubernetesmongodb/GUIDE.md). Declare a KubernetesMongodbBackup for the moment a change needs its own restore point: before a schema migration, a major-version upgrade, a bulk data fix. It sits in the same chart as the change, so the restore point and the reason for it are reviewed together.

## The outcome is the backup's status

The module's apply returns once the operator has the backup; it does not wait for the data to land, because a large backup outlasts any apply. The run's outcome is the backup's own status, and the kind declares where it lives, so Planton's infra job waits for it: the job shows the backup `running`, ends when it is `ready`, and fails with the operator's reason when it ends in `error` or `canceled` (a storage the pods cannot reach, an identity the bucket refuses). A change composed after the backup in a chart therefore starts only once the backup is safe. The job waits up to six hours; a backup still running then fails the job with the operator's waiting reason, and the backup itself carries on.

A failed backup is never taken again under its name. Change its spec, or declare a new backup, to take another; until then every run of the chart reports the same failure, and what depends on the backup waits.

Applied with the open-source CLI alone, nothing waits; read the outcome before acting on it:

```bash
kubectl get psmdb-backup before-schema-v2 -n prod-mongo
```

A `KubernetesMongodbRestore` whose `backupName` references the backup also waits on its own: Percona starts the restore only once the backup is ready, and fails it if the backup failed.

## Whether the data outlives the resource

By default it does: deleting the resource deletes the backup object, and the data stays in storage, still restorable by its location (`backupSource` on a restore). List `percona.com/delete-backup` in `finalizers` for a restore point that should go with its resource. The operator then deletes the data, with four limits worth knowing:

- only a backup that is `ready` or `canceled`: deleting one still running cancels it and leaves what it wrote;
- never an incremental backup (the kind refuses the finalizer on one);
- not the newest backup the oplog builds on while the cluster's point-in-time recovery is on: the object waits in deletion until a newer backup exists or point-in-time recovery is off;
- only while the KubernetesPerconaMongoOperator runs: it also releases a lock it keeps on every backup, so every delete needs it. In a chart that holds the operator, the chart removes it last; an operator outside the chart must outlive its backups.

On a keyless storage, GCS included, the operator deletes the data as its own identity, so the operator needs the bucket too. On a keyless GCS storage two things must also hold, or the removal waits forever:

- the cluster still exists: with the cluster gone, operator 1.24.0 falls back to a client that asks for a key. In a set, the reference to the cluster removes the backup first;
- the object is deleted in the background, as this kind and `kubectl delete` do. A foreground delete (`--cascade=foreground`) rewrites the object while the operator works; the operator then fails to save it, tries again, and takes the same fallback.

## How a change reaches the backup

The backup keeps its resource's name, which is what a restore references. The operator never reads a backup's spec twice, so changing the spec (another storage, another type) replaces the object under the same name: the old one is deleted first, its own finalizers deciding its data, and a new backup is taken. With `percona.com/delete-backup`, that deletes the old restore point before the new one exists; declare a second backup instead when the old one must stay until the new one is safe. Adding or removing the finalizer changes the backup in place and never takes a new one. A restore that references the backup does not run again when the backup is taken again.

## On the diagram

The backup draws as its own node with an edge to its cluster, and a restore that references it draws an edge to the backup.

## Pairs well with

- KubernetesMongodb — the cluster backed up, and its storages.
- KubernetesMongodbRestore — the restore that references the backup.
- KubernetesPerconaMongoOperator — takes the backup and deletes its data.
