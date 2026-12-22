# KubernetesMongodbRestore Guide

The judgment this guide carries: a restore is a run, so the decisions that matter are where it lands (over the live cluster or into a new one), which backup it starts from, and how it is retired once it has run.

## In place, or into a new cluster

Restore **in place** (`clusterName` is the live cluster) when the data is wrong and the cluster is not: a migration that corrupted a collection, a bulk delete that ran against production. Everything written after the backup, or after the `pitr` moment, is gone once the run is ready, so the time you restore to is the only decision. From a physical or incremental backup the cluster takes no connections until the run is ready; from a logical backup it stays up while its data is rewritten under the application. Stop the writers first either way.

Restore **into a new cluster** when the live data must survive the restore: to read last week's state beside today's, to recover a few documents by hand, to rehearse the bad day, or because the source cluster is gone. Declare a second KubernetesMongodb that names the source's storage block (same bucket, same `prefix`) and runs with the source's system users Secret in `secrets.users`, then restore into it from `backupSource`, since the new cluster does not know the source's backup objects.

The operator checks the backup against what the target cluster's backup agent has read from the storage, and the agent reads it when the cluster starts. A backup taken after the target came up is unknown to it, and the run fails with `get backup meta: not found`. Have the target read its storage again first, then declare the restore:

```bash
kubectl annotate psmdb <target-cluster> -n <namespace> percona.com/resync-pbm=true
```

The operator swaps the annotation for `percona.com/resync-in-progress` and removes that once the read is done; declare the restore after it is gone. A target created after the backup was taken needs none of this. The [disaster-recovery pattern](../../_patterns/stateful-kind-disaster-recovery.md) carries the credential rule and the GKE set.

Restore **only some namespaces** in place with `selective` when one collection is wrong and the rest of the cluster must keep its newer writes. It needs a logical backup; a cluster that backs up only physically has no selective restore, which is a reason to keep a logical task beside the physical one when collection-level recovery matters.

## Which backup it starts from

- **A KubernetesMongodbBackup, by reference** (`backupName.valueFrom`): the backup taken before the change, in the same chart. The run waits for that backup to be ready and fails if it failed. Declaring a restore runs it, so the way back after a bad change is declared only once the change has gone wrong, never in the chart up front beside the backup.
- **A scheduled task's backup, by name** (`backupName.value`): the nightly ones. List them before choosing; their names carry the task and the time.
- **A location in storage** (`backupSource`): a backup the cluster never knew, from another cluster or from before a rebuild.

Point-in-time recovery (`pitr`) replays the oplog on top of the backup, so it needs the backup the oplog builds on and point-in-time recovery on at the time. Restoring to `latest` is the "lose as little as possible" choice after a cluster loss; restoring to a `date` is the choice after a bad change, set to just before it.

## Conventions and gotchas

- **One declaration, one run.** The run is named after the resource and its spec, so applying the same declaration again changes nothing, and changing it (another backup, another moment) runs a new restore. Never delete the run's object to tidy up while the resource is still declared: the next apply creates it again and restores again over whatever has been written since. Retire a restore by removing the resource from the chart.
- **The apply hands the run to the operator; the infra job waits for it.** The module does not wait for the data. The run's status is declared as its outcome, so Planton's infra job shows the restore `running`, ends when it is `ready`, and fails with the operator's reason when it ends in `error` or is `rejected`; anything composed after the restore in a chart starts only once the data is back. The job waits up to six hours, and a restore still running then fails the job while the restore carries on. A failed restore never runs again under its declaration: change it to run another. Applied with the open-source CLI alone, read the outcome on the run (`kubectl get psmdb-restore`) before anything that depends on the restored data starts.
- **On GKE with keyless storage, the operator needs its own identity first.** The operator reads storage to check the backup before the run starts, so a restore without the operator's binding fails before it begins. Bind it when the cluster is built, not on the bad day.
- **Restores and a live migration exclude each other.** A KubernetesMongodbClusterSync holding the target blocks the restore until the sync is finalized or deleted.

## On the diagram

The restore draws as its own node with an edge to the cluster it restores into, and an edge to the KubernetesMongodbBackup when `backupName` references one. A restore into a new cluster draws that cluster beside the live one, which is the picture a reviewer needs before approving a bad-day change.

## Pairs well with

- [KubernetesMongodb](../kubernetesmongodb/GUIDE.md) — the cluster restored into; its storage block is what a new cluster copies.
- [KubernetesMongodbBackup](../kubernetesmongodbbackup/GUIDE.md) — the restore point taken before a change, referenced by `backupName`.
- [KubernetesPerconaMongoOperator](../kubernetesperconamongooperator/GUIDE.md) — runs the restore; its own identity on keyless storage.
