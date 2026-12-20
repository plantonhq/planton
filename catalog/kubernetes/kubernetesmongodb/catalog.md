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

### CLI

```bash
planton apply -f mongodb.yaml
```

## Key Configuration

- **`replsets`** — each replica set's size, resources and data volume; three members is the production shape.
- **`sharding`** — config servers and mongos routers, each replica set a shard.
- **`tls.mode`** — `requireTLS` for production.
- **`users`** — application users with roles; passwords the operator generates into Secrets.
- **`backup`** — storages (GCS, S3, R2, Azure, MinIO, OSS, OCI), schedules, retention and point-in-time recovery; keyless on GKE, EKS and OKE.

## Outputs and Dependencies

### What This Kind Consumes

- `KubernetesNamespace` — the namespace.
- `KubernetesServiceAccount` — the pod groups' identity, for keyless backups.
- `KubernetesSecret` — keyed storages' credentials, user passwords, custom TLS.
- `KubernetesIssuer` / `KubernetesClusterIssuer` — a cert-manager issuer for the certificates.
- `KubernetesStorageClass`, `KubernetesPriorityClass`, `KubernetesConfigMap`, `KubernetesOpenBao`.

### What This Kind Provides

- `namespace`, `cluster_name`, `service`, `kube_endpoint`, `replica_set`, `port_forward_command`, `admin_password_secret`, `connection_uri`.

## Works With

- `KubernetesPerconaMongoOperator` — runs the cluster.
- `KubernetesMongodbRestore` — restores a backup into it.
- `KubernetesMongodbClusterSync` — migrates a live MongoDB into it.
