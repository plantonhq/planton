# MongoDB Restore

Restores a backup into a MongoDB cluster run by the Percona Operator for MongoDB: one of the cluster's own backups by name, or another cluster's backup located in storage, optionally rolled forward to a point in time. The spec is Percona's own PerconaServerMongoDBRestore resource at operator 1.24.0.

## What Gets Created

- **A PerconaServerMongoDBRestore** — one restore run in the target cluster's namespace, named after the resource plus a hash of its spec. The operator replays the backup into the running cluster.

## Before You Deploy

### Planton Setup

- **Kubernetes Provider Connection** — an active connection with kubeconfig credentials for the target cluster.

### Kubernetes Cluster

- **The target `KubernetesMongodb`**, ready, declaring the storage the backup is in.
- **For another cluster's backup**: the target runs with the source's system users Secret (`secrets.users`), because restored data carries the source's users.

## Deploy

### CLI

```bash
planton apply -f restore.yaml
```

## Key Configuration

- **`clusterName`** — the target cluster.
- **`backupName` or `backupSource`** — which backup.
- **`pitr`** — a moment to stop at, or the latest archived oplog.

## Outputs and Dependencies

### What This Kind Consumes

- `KubernetesMongodb` — the target cluster and its namespace.

### What This Kind Provides

- `restore_name`, `namespace`.

## Works With

- `KubernetesMongodb` — the cluster restored into.
- `KubernetesPerconaMongoOperator` — runs the restore.
