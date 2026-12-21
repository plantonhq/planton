# MongoDB

Declares a MongoDB cluster run by the Percona Operator for MongoDB: replica sets with automated failover, an optional sharded topology, TLS, users and roles, backups to object storage with point-in-time recovery, monitoring and logs. The spec is Percona's own PerconaServerMongoDB resource at operator 1.24.0, every setting typed and checked, with the ones most deployments decide listed first.

## What Gets Created

When you deploy this Infra Component, the IaC module provisions:

- **A PerconaServerMongoDB** — the cluster's declaration, which the operator turns into StatefulSets, Services, certificates, the system users Secret and backup agents.
- **Kubernetes Labels** — resource metadata labels (resource name, kind, organization, environment) on the object.

The deploy finishes when the cluster reports ready.

## Before You Deploy

### Planton Setup

- **Kubernetes Provider Connection** — an active connection with kubeconfig credentials for the target cluster.
- **Planton Runner** — required when using Runner-based credential delivery.

### Kubernetes Cluster

- **Percona Operator for MongoDB** (`KubernetesPerconaMongoOperator`) installed and watching the target namespace.
- **The target namespace** exists (`KubernetesNamespace`).
- **For keyless backups**: GKE Workload Identity, EKS IRSA or Pod Identity, or OKE workload identity, and a `KubernetesServiceAccount` carrying it.

## Deploy

### Console

Open the deployment store, find **MongoDB**, and click **Deploy**. Start from the **Replica Set** preset in the [Presets](#presets) tab, or from **GKE Replica Set with Keyless GCS Backups** for a cluster backed up with no stored key.

### CLI

Create a manifest and apply it:

```yaml
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesMongodb
metadata:
  name: prod-mongo
  org: acme-corp
  env: prod
spec:
  namespace:
    value: prod-mongo
  replsets:
    - name: rs0
      size: 3
      affinity:
        antiAffinityTopologyKey: topology.kubernetes.io/zone
      resources:
        requests:
          cpu: "1"
          memory: 2Gi
      volumeSpec:
        persistentVolumeClaim:
          resources:
            requests:
              storage: 100Gi
  tls:
    mode: requireTLS
```

```shell
planton apply -f prod-mongo.yaml
```

This creates a three-member replica set spread across zones, with TLS required on every connection; the deploy finishes when the cluster reports ready. An Infra Job tracks the provisioning in real time.

### InfraChart

Inside an Infra Chart, wire the namespace and the backup bucket by reference instead of typing them:

```yaml
spec:
  namespace:
    valueFrom:
      kind: KubernetesNamespace
      name: prod-mongo-namespace
      fieldPath: spec.name
  backup:
    enabled: true
    storages:
      gcs:
        type: gcs
        main: true
        gcs:
          bucket:
            valueFrom:
              kind: GcpGcsBucket
              name: prod-mongo-backups
              fieldPath: status.outputs.bucket_name
          keyless: true
```

The InfraPipeline deploys the namespace and the bucket first, then the cluster against them.

## Key Configuration

These are the most important decisions when configuring a MongoDB cluster. Explore the full field reference in the [API Explorer](#api-explorer) tab.

**Replica set size** — one member is a single point of failure; three is the production shape, because a majority survives a member loss and elects a new primary in seconds. Spread the members with `affinity.antiAffinityTopologyKey` (per node by default, per zone with `topology.kubernetes.io/zone`), or one zone outage can take the quorum.

**Sharding is a creation-time shape** — with `sharding.enabled`, each replica set is a shard behind config servers and mongos routers, and applications connect through mongos. Choose it for data or write throughput one replica set cannot hold; it adds pods and operational surface you pay for from day one.

**TLS** — `tls.mode: requireTLS` refuses unencrypted connections; the certificates come from cert-manager (the operator's own issuer, or yours by reference) or from Secrets you bring.

**Backups are a storage plus a schedule** — `backup.storages` names where backups go and `backup.tasks` when they run, with retention; `backup.pitr` archives the oplog between backups so a restore lands at any second. A storage is keyless on GKE, EKS and OKE, where the pods' identity writes to the bucket and the operator needs an identity of its own too; everywhere else it takes keys from a Secret.

**The bucket is a reference** — on GCS the storage's `bucket` points at the GCP GCS Bucket in the same composition, so the bucket exists before the cluster and its name is never typed twice; a literal names a bucket outside the catalog.

**crVersion** — settings added in an operator release take effect only when `crVersion` is at least that release, and the Percona Operator for MongoDB must serve it.

## Outputs and Dependencies

### What This Kind Consumes

| Dependency | Field | Reference Path |
|---|---|---|
| Kubernetes Namespace | `spec.namespace` | `spec.name` |
| Kubernetes ServiceAccount | `spec.replsets[].serviceAccountName` (and the other pod groups) | `status.outputs.service_account_name` |
| GCP GCS Bucket | `spec.backup.storages.*.gcs.bucket` | `status.outputs.bucket_name` |
| Kubernetes Secret | keyed storages' `credentialsSecret`, `secrets.*` | `status.outputs.secret_name` |
| Kubernetes StorageClass | `volumeSpec.persistentVolumeClaim.storageClassName` | `status.outputs.storage_class_name` |

### What This Kind Provides

After provisioning, `status.outputs` contains values that downstream Infra Components can reference:

| Output | Description | Common Downstream Use |
|---|---|---|
| `namespace` | The namespace the cluster runs in | Where a backup, restore or sync is created |
| `cluster_name` | The cluster's name | What a backup, restore or sync names as its cluster |
| `kube_endpoint` | The in-cluster address | Application connection settings |
| `connection_uri` | The connection string, with no credentials | A sync's source; application configuration |
| `admin_password_secret` | The Secret key holding the database-admin password | Administrative access |

## Common Patterns

**Development or a test environment** — one member, no backups: start from the **Single Instance** preset. It is never the shape for data you cannot lose, because a node loss is an outage and a disk loss is the data.

**Production replica set** — three members spread across nodes, TLS required, and the cluster's own nightly backup task with point-in-time recovery: start from the **Replica Set** preset and add a storage.

**Keyless backups on GKE** — the storage authenticates as the pods' Workload Identity, and its bucket is a reference to the GCP GCS Bucket in the same composition, so the bucket deploys first and no key exists anywhere: start from the **GKE Replica Set with Keyless GCS Backups** preset, and give the Percona Operator for MongoDB its own identity on the bucket too.

**Backups outside the cluster's cloud** — Cloudflare R2 charges no egress, so restoring into another cloud costs nothing to read: start from the **Replica Set with Cloudflare R2 Backups** preset.

## Works With

- [**Percona Operator for MongoDB**](/infra-catalog/kubernetes-percona-mongo-operator) — runs the cluster; required.
- [**MongoDB Backup**](/infra-catalog/kubernetes-mongodb-backup) — a backup taken at a moment you choose.
- [**MongoDB Restore**](/infra-catalog/kubernetes-mongodb-restore) — restores a backup into the cluster.
- [**MongoDB Cluster Sync**](/infra-catalog/kubernetes-mongodb-cluster-sync) — migrates a live MongoDB into it.
- [**GCP GCS Bucket**](/infra-catalog/gcp-gcs-bucket) — where keyless GCS backups land, by reference.
