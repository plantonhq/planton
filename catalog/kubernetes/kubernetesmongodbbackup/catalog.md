# MongoDB Backup

Takes one backup of a MongoDB cluster run by the Percona Operator for MongoDB, at the moment you declare it: the restore point before a schema migration, an upgrade or a bulk data fix. The spec is Percona's own PerconaServerMongoDBBackup resource at operator 1.24.0. A KubernetesMongodbRestore restores it by reference.

## What Gets Created

- **A PerconaServerMongoDBBackup** — one backup in the cluster's namespace, named as the resource. The cluster's own backup agents write it to the storage the cluster declares.

## Before You Deploy

### Planton Setup

- **Kubernetes Provider Connection** — an active connection with kubeconfig credentials for the target cluster.

### Kubernetes Cluster

- **The `KubernetesMongodb` to back up**, ready, declaring the storage to write to (`backup.storages`). On GKE and EKS that storage can be keyless.
- **The `KubernetesPerconaMongoOperator`**, which takes the backup and, with `percona.com/delete-backup`, deletes its data when the backup is deleted.

## Deploy

### CLI

```bash
planton apply -f backup.yaml
```

The apply returns once the operator has the backup. Read the outcome with `kubectl get psmdb-backup <name> -n <namespace>`: `ready` with its destination, or `error` with the reason.

## Key Configuration

- **`clusterName` and `storageName`** — the cluster and which of its storages.
- **`type`** — `logical` (portable), `physical` (fast for large data), incremental, or `external` volume snapshots (tech preview upstream).
- **`finalizers`** — unset keeps the data in storage when the backup is deleted; `percona.com/delete-backup` deletes it too.

## Outputs and Dependencies

### What This Kind Consumes

- `KubernetesMongodb` — the cluster and its namespace.

### What This Kind Provides

- `backup_name` (what a `KubernetesMongodbRestore` references), `namespace`.

## Works With

- `KubernetesMongodb` — the cluster backed up.
- `KubernetesMongodbRestore` — restores the backup by reference.
- `KubernetesPerconaMongoOperator` — takes the backup and deletes its data.
