# MongoDB Restore

Restores a backup into a MongoDB cluster run by the Percona Operator for MongoDB: one of the cluster's own backups by name, or another cluster's backup located in storage, optionally rolled forward to a point in time. The spec is Percona's own PerconaServerMongoDBRestore resource at operator 1.24.0.

## What Gets Created

- **A PerconaServerMongoDBRestore** — one restore run in the target cluster's namespace, named after the resource plus a hash of its spec. The operator replays the backup into the target cluster; from a physical or incremental backup the cluster takes no connections until the run is ready.

## Before You Deploy

### Planton Setup

- **Kubernetes Provider Connection** — an active connection with kubeconfig credentials for the target cluster.

### Kubernetes Cluster

- **The target `KubernetesMongodb`**, ready, declaring the storage the backup is in.
- **For another cluster's backup**: the target runs with the source's system users Secret (`secrets.users`), because restored data carries the source's users.

## Deploy

### Console

Open the deployment store, find **MongoDB Restore**, and click **Deploy**. Start from the **Restore a Named Backup** preset in the [Presets](#presets) tab.

### CLI

Create a manifest and apply it:

```yaml
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesMongodbRestore
metadata:
  name: orders-restore
  org: acme-corp
  env: prod
spec:
  namespace:
    value: prod-mongo
  clusterName:
    value: prod-mongo
  backupName:
    value: before-schema-v2
```

```shell
planton apply -f orders-restore.yaml
```

This restores the backup `before-schema-v2` into `prod-mongo`; everything written since the backup is gone once the run is ready. The apply returns once the operator has the run; read its outcome with `kubectl get perconaservermongodbrestore -n prod-mongo`. An Infra Job tracks the provisioning in real time.

### InfraChart

Inside an Infra Chart, reference the cluster and the backup taken before the change:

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
  backupName:
    valueFrom:
      kind: KubernetesMongodbBackup
      name: before-schema-v2
      fieldPath: status.outputs.backup_name
```

The InfraPipeline deploys the cluster and the backup first; Percona starts the restore only once the backup is ready.

## Key Configuration

These are the most important decisions when configuring a MongoDB restore. Explore the full field reference in the [API Explorer](#api-explorer) tab.

**Where it lands** — into the live cluster, which loses everything written since the backup or the chosen moment, or into a new cluster declared on the same storage, which leaves the live data untouched. The guide weighs the two.

**Which backup** — a MongoDB Backup by reference (the restore waits for it), a scheduled backup by name, or a backup's location in storage (`backupSource`) for a backup the cluster never knew.

**`pitr`** — replays the oplog on top of the backup, to a `date` or to the `latest` chunk; it needs point-in-time recovery on when the backup was taken.

**One declaration, one run** — the run is named after the resource and its spec, so an unchanged declaration never runs again and a changed one restores again. Retire a restore by removing the resource; never delete its object while it is still declared.

## Outputs and Dependencies

### What This Kind Consumes

| Dependency | Field | Reference Path |
|---|---|---|
| MongoDB | `spec.namespace` | `status.outputs.namespace` |
| MongoDB | `spec.clusterName` | `status.outputs.cluster_name` |
| MongoDB Backup | `spec.backupName` | `status.outputs.backup_name` |

### What This Kind Provides

This kind has no outputs a downstream resource consumes: `restore_name` and `namespace` name the run, for reading its outcome.

## Common Patterns

**Roll back a bad change in place** — restore the backup taken before the change, by reference to its MongoDB Backup, into the live cluster: start from the **Restore a Named Backup** preset. Everything written since the backup is gone afterwards; stop the writers first.

**Recover to a moment** — replay the oplog on top of the last backup up to just before the mistake: start from the **Restore to a Point in Time** preset. It needs point-in-time recovery on when the backup was taken.

**Restore beside the live data** — declare a second MongoDB cluster on the same storage and restore into it from the backup's location, to read old data without touching today's.

## Works With

- [**MongoDB**](/infra/catalog/kubernetes/mongodb) — the cluster restored into.
- [**MongoDB Backup**](/infra/catalog/kubernetes/mongodb-backup) — the restore point it references.
- [**Percona Operator for MongoDB**](/infra/catalog/kubernetes/percona-mongo-operator) — runs the restore.
