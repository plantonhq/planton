# GKE Replica Set with Keyless GCS Backups

The production replica set on GKE, backed up nightly to Google Cloud Storage with point-in-time recovery, and no stored key: the backup agents authenticate through GKE Workload Identity.

## When to Use

- MongoDB on GKE with Workload Identity enabled (the cluster's workload pool and the node pool's GKE metadata server).
- You want backups without a service account key to rotate or leak.

## How It Works

Every data member runs a Percona Backup for MongoDB agent beside mongod, as the `prod-mongo-backup` ServiceAccount. That ServiceAccount's workload identity names a Google service account, and `keyless: true` tells PBM to use Application Default Credentials instead of a key. The nightly task writes a physical backup, point-in-time recovery streams the oplog between backups, and the 14 newest backups are kept.

## Key Configuration Choices

- **`keyless: true`.** Set instead of `credentialsSecret`. A manifest that sets keyless and forgets a pod group's `serviceAccountName` is refused before anything is created.
- **`serviceAccountName` on the replica set.** Hidden and non-voting members, and the config servers of a sharded cluster, need it too; arbiters and mongos run no agent.
- **`type: physical`.** A copy of the data files: faster to take and restore than a logical dump for large data.
- **`retention.count: 14` with `deleteFromStorage: true`.** Two weeks of nightly backups; older ones are deleted from the bucket, not only forgotten.

## Prerequisites

- A `GcpServiceAccount` with no key, and a `KubernetesServiceAccount` named `prod-mongo-backup` in `prod-mongo` with `workloadIdentity.gke` set to that service account.
- A `GcpGkeWorkloadIdentityBinding` that lets the Kubernetes ServiceAccount act as the Google service account, its `ksaNamespace` and `ksaName` referencing the KubernetesServiceAccount.
- The bucket grants that Google service account object access.
- The KubernetesPerconaMongoOperator's own identity on the bucket too (its `02-gke-workload-identity` preset, a binding referencing its `namespace` and `service_account_name` outputs, and a grant on the bucket): the operator checks a backup before a restore and deletes a backup's data.

## Placeholders to Replace

| Placeholder | Description |
|---|---|
| `<backups-bucket>` | The GCS bucket the backups go to. |
