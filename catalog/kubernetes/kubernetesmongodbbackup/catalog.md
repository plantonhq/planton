# MongoDB Backup

Takes one backup of a MongoDB cluster run by the Percona Operator for MongoDB, at the moment you declare it: the restore point before a schema migration, an upgrade or a bulk data fix. The spec is Percona's own PerconaServerMongoDBBackup resource at operator 1.24.0. A MongoDB Restore restores it by reference.

## What Gets Created

- **A PerconaServerMongoDBBackup** — one backup in the cluster's namespace, named as the resource. The cluster's own backup agents write it to the storage the cluster declares.

## Before You Deploy

### Planton Setup

- **Kubernetes Provider Connection** — an active connection with kubeconfig credentials for the target cluster.

### Kubernetes Cluster

- **The `KubernetesMongodb` to back up**, ready, declaring the storage to write to (`backup.storages`). On GKE and EKS that storage can be keyless.
- **The `KubernetesPerconaMongoOperator`**, which takes the backup and, with `percona.com/delete-backup`, deletes its data when the backup is deleted.

## Deploy

### Console

Open the deployment store, find **MongoDB Backup**, and click **Deploy**. Start from the **Backup Before a Change** preset in the [Presets](#presets) tab.

### CLI

Create a manifest and apply it:

```yaml
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesMongodbBackup
metadata:
  name: before-schema-v2
  org: acme-corp
  env: prod
spec:
  namespace:
    value: prod-mongo
  clusterName:
    value: prod-mongo
  storageName: gcs
  type: logical
```

```shell
planton apply -f before-schema-v2.yaml
```

This takes one logical backup of `prod-mongo` into its `gcs` storage. The apply returns once the operator has the backup; read the outcome with `kubectl get psmdb-backup before-schema-v2 -n prod-mongo`: `ready` with its destination, or `error` with the reason. An Infra Job tracks the provisioning in real time.

### InfraChart

Inside an Infra Chart, reference the cluster so the backup lands beside it:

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
  storageName: gcs
```

The InfraPipeline deploys the cluster first, then takes the backup against it.

## Key Configuration

These are the most important decisions when configuring a MongoDB backup. Explore the full field reference in the [API Explorer](#api-explorer) tab.

**Whether the data outlives the resource** — unset `finalizers` keeps the backup's data in storage when the resource is deleted, still restorable by its location; `percona.com/delete-backup` deletes the data with it. The operator never deletes an incremental backup's data, nor the newest backup point-in-time recovery builds on.

**`type`** — `logical` is portable and allows restoring only some namespaces; `physical` is faster to take and restore for large data, but restoring it takes the cluster offline until the run is ready; `incremental` chains physical changes since a base; `external` is volume snapshots.

**A change takes a new backup** — the operator never reads a backup's spec twice, so changing the spec replaces the object under the same name: the old one is deleted first (its finalizers decide its data), then a new backup is taken. Declare a second backup when the old one must stay until the new one is safe.

## Outputs and Dependencies

### What This Kind Consumes

| Dependency | Field | Reference Path |
|---|---|---|
| MongoDB | `spec.namespace` | `status.outputs.namespace` |
| MongoDB | `spec.clusterName` | `status.outputs.cluster_name` |

### What This Kind Provides

After provisioning, `status.outputs` contains values that downstream Infra Components can reference:

| Output | Description | Common Downstream Use |
|---|---|---|
| `backup_name` | The backup's name, which is the resource's | What a MongoDB Restore names as `backupName` |

## Common Patterns

**A restore point before a risky change** — declared in the same composition as the migration or upgrade it protects; a MongoDB Restore that references it is the way back, declared only if the change goes wrong: start from the **Backup Before a Change** preset. Check the backup reports `ready` before the change runs.

**A large cluster's one-off snapshot that goes with its resource** — a physical backup is faster to take and restore for large data, and `percona.com/delete-backup` removes its data from storage when the resource is deleted: start from the **Physical Backup, Deleted With the Resource** preset. Leave the finalizer out for a backup whose data must outlive the resource.

## Works With

- [**MongoDB**](/infra-catalog/kubernetes-mongodb) — the cluster backed up, and its storages.
- [**MongoDB Restore**](/infra-catalog/kubernetes-mongodb-restore) — restores the backup by reference, once it is ready.
- [**Percona Operator for MongoDB**](/infra-catalog/kubernetes-percona-mongo-operator) — takes the backup and deletes its data.
