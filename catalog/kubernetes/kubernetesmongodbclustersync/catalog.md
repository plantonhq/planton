# MongoDB Cluster Sync

Migrates a live MongoDB into a MongoDB cluster run by the Percona Operator for MongoDB, with no downtime: copies the data, follows the source's changes, and is paused or finalized for the cutover. The spec is Percona's own PerconaServerMongoDBClusterSync resource at operator 1.24.0.

## What Gets Created

- **A PerconaServerMongoDBClusterSync** — in the target cluster's namespace. The operator creates the PCSM Deployment, its Secrets and a target user, and runs the sync.

## Before You Deploy

### Planton Setup

- **Kubernetes Provider Connection** — an active connection with kubeconfig credentials for the target cluster.

### Kubernetes Cluster

- **The target `KubernetesMongodb`**, ready, at crVersion 1.24.0.
- **A source user** that can read every database and its oplog, its `username` and `password` in a `KubernetesSecret` in the target's namespace.
- **Network reach** from the target cluster's pods to the source.

## Deploy

### CLI

```bash
planton apply -f sync.yaml
```

## Key Configuration

- **`source.uri` and `source.credentialsSecret`** — where to copy from, and as whom.
- **`mode`** — `running`, `paused`, then `finalized` at the cutover.
- **`size`** — standby PCSM instances for a long-running sync.

## Outputs and Dependencies

### What This Kind Consumes

- `KubernetesMongodb` — the target cluster, its namespace, and optionally a catalog source's `connection_uri`.
- `KubernetesSecret` — the source user's credentials.

### What This Kind Provides

- `cluster_sync_name`, `namespace`.

## Works With

- `KubernetesMongodb` — the target cluster.
- `KubernetesPerconaMongoOperator` — runs the sync.
