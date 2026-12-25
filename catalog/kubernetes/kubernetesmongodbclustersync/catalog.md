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

### Console

Open the deployment store, find **MongoDB Cluster Sync**, and click **Deploy**. Start from the **Migrate a Live MongoDB into a Catalog Cluster** preset in the [Presets](#presets) tab.

### CLI

Create a manifest and apply it:

```yaml
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesMongodbClusterSync
metadata:
  name: legacy-to-prod
  org: acme-corp
  env: prod
spec:
  namespace:
    value: prod-mongo
  clusterName:
    value: prod-mongo
  source:
    uri:
      value: mongodb://legacy-mongo-0.example.internal:27017,legacy-mongo-1.example.internal:27017,legacy-mongo-2.example.internal:27017/?replicaSet=rs0
    credentialsSecret:
      value: legacy-mongo-sync-user
  mode: running
```

```shell
planton apply -f legacy-to-prod.yaml
```

This starts copying the source replica set into `prod-mongo` and then follows its changes until the sync is finalized. An Infra Job tracks the provisioning in real time.

### InfraChart

Inside an Infra Chart, reference the target cluster and the Secret with the source's credentials:

```yaml
spec:
  namespace:
    valueFrom:
      kind: KubernetesMongodb
      name: prod-mongo
      fieldPath: status.outputs.namespace
  clusterName:
    valueFrom:
      kind: KubernetesMongodb
      name: prod-mongo
      fieldPath: status.outputs.cluster_name
  source:
    credentialsSecret:
      valueFrom:
        kind: KubernetesSecret
        name: legacy-mongo-sync-user
        fieldPath: status.outputs.secret_name
```

The InfraPipeline deploys the target cluster and the Secret first, then starts the sync.

## Key Configuration

These are the most important decisions when configuring a MongoDB cluster sync. Explore the full field reference in the [API Explorer](#api-explorer) tab.

**`mode` is the migration's lifecycle** — `running` copies and follows, `paused` holds, and `finalized` builds the indexes and ends the sync, one-way. The cutover: stop writes to the source, wait for `status.lagTimeSeconds` to reach 0, finalize, then point applications at the target.

**Deleting before finalizing is the abort** — the sync stops, the source is untouched, and the target keeps a partial copy without its indexes; declaring a sync again starts a fresh copy. After finalizing, deleting is cleanup.

**`excludeNamespaces`** — databases or collections that must not move, read when the sync starts.

**The target is held while the sync runs** — its backups and restores wait until the sync is finalized or deleted, so take the migrated cluster's first backup right after the cutover.

## Outputs and Dependencies

### What This Kind Consumes

| Dependency | Field | Reference Path |
|---|---|---|
| MongoDB | `spec.namespace` | `status.outputs.namespace` |
| MongoDB | `spec.clusterName` | `status.outputs.cluster_name` |
| MongoDB | `spec.source.uri` (a catalog source) | `status.outputs.connection_uri` |
| Kubernetes Secret | `spec.source.credentialsSecret` | `status.outputs.secret_name` |

### What This Kind Provides

This kind has no outputs a downstream resource consumes: `cluster_sync_name` and `namespace` name the sync, for reading its lag and state.

## Common Patterns

**Move an existing MongoDB in** — copy a running source into a catalog cluster, follow its changes, and finalize at a short cutover: start from the **Migrate a Live MongoDB into a Catalog Cluster** preset.

**A long-running sync with a standby** — two PCSM instances, one on standby, for a copy that runs for days, leaving out the databases that should not move: start from the **Long-Running Sync with a Standby** preset. The excluded list is read when the sync starts.

## Works With

- [**MongoDB**](/infra/catalog/kubernetes/mongodb) — the target, and the source when it is a catalog cluster.
- [**Percona Operator for MongoDB**](/infra/catalog/kubernetes/percona-mongo-operator) — runs the sync.
- [**MongoDB Backup**](/infra/catalog/kubernetes/mongodb-backup) — the migrated cluster's first backup, after the cutover.
