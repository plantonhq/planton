# Kubernetes MongoDB

Declares a Percona Server for MongoDB cluster: the `psmdb.percona.com/v1` PerconaServerMongoDB custom resource, field for field, as Percona's documentation and its sample `cr.yaml` write it, run by the Percona Operator for MongoDB (a `KubernetesPerconaMongoOperator`). Replica sets with automated failover, an optional sharded topology, TLS, users and roles, backups with point-in-time recovery, monitoring and logs. The spec is pinned to operator 1.24.0, the release the operator kind installs, and a test holds it to that definition key for key.

## When NOT to Use This

- **The operator is not on the cluster yet.** Deploy `KubernetesPerconaMongoOperator` first, watching this cluster's namespace (its own, or cluster-wide).
- **You want a managed cloud MongoDB.** Use a vendor-operated service; this kind runs MongoDB on your Kubernetes cluster.
- **You want to restore a backup or migrate a live MongoDB in.** Those are `KubernetesMongodbRestore` and `KubernetesMongodbClusterSync`, each referencing this cluster.

## The essential settings

Every setting Percona offers is in the spec. Most deployments decide these, and the reference, `planton explain` and the skills list them first:

| Setting | What it decides |
|---|---|
| `crVersion`, `image` | The operator API version (default 1.24.0) and the Percona Server image (default `8.3.17-5`; `8.0.38-16` and `7.0.48-25` are supported too). |
| `replsets[].name`, `size` | Each replica set; 3 members, odd, is the production shape. |
| `replsets[].resources`, `volumeSpec` | CPU and memory per member, and the data volume claim. |
| `replsets[].serviceAccountName` | The identity a keyless backup authenticates as. |
| `replsets[].expose`, `arbiter` | A Service per member for clients outside the cluster; a vote-only member. |
| `sharding` | Config servers and mongos routers; each replica set becomes a shard. |
| `tls.mode` | `preferTLS` (default) or `requireTLS`. |
| `users` | Application users with roles; the operator generates passwords into the Secrets they name. |
| `backup` | Storages, scheduled tasks and point-in-time recovery through Percona Backup for MongoDB. |
| `pmm.enabled` | Monitoring through PMM 3. |
| `unsafeFlags` | Development-only exceptions to the operator's safety checks. |

## What Gets Created

- **One PerconaServerMongoDB** in the namespace, carrying the spec as written, with Planton's identity labels and its finalizers (`percona.com/delete-psmdb-pods-in-order` unless the spec lists its own).

The operator creates the rest, named after `metadata.name`: a StatefulSet and Service per replica set (`<name>-<rs>`), the config servers and `<name>-mongos` when sharded, the system users Secret `<name>-secrets`, TLS certificates, and the backup agents beside every data member.

The apply finishes when the cluster reports `ready`, so anything composed on it (an application, a restore, a sync) starts against a database that takes connections. A paused or unmanaged cluster never reports ready and is not waited on.

## Rules checked before anything is created

- A replica set needs an odd size of at least 3, or with one arbiter an even size of at least 4, unless `unsafeFlags.replsetSize`.
- `tls.mode: disabled` needs `unsafeFlags.tls`.
- A sharded cluster needs `configsvrReplSet` and `mongos`.
- With more than one storage, exactly one is `main`; a task names a declared storage; a storage's `type` names the block it uses.
- An `s3` storage on `storage.googleapis.com` is refused: use `gcs`.
- A keyless storage needs `serviceAccountName` on every pod group that runs the backup agent.

## Keyless backups

`gcs.keyless: true` on GKE, `s3.keyless: true` on EKS and `oci.credentials.type: okeWorkloadIdentity` on OKE authenticate as the pods' ServiceAccount: reference a `KubernetesServiceAccount` whose workload identity the bucket grants, in `serviceAccountName` of each replica set, its hidden and non-voting members, and the config servers. Keyed storages take `credentialsSecret`, a `KubernetesSecret` holding the keys under the names Percona Backup for MongoDB reads (each field's comment lists them).

## Outputs

| Output | Description |
|---|---|
| `namespace` | The cluster's namespace. |
| `cluster_name` | The PerconaServerMongoDB's name. |
| `service` | `<name>-<rs>`, or `<name>-mongos` when sharded. |
| `kube_endpoint` | `<service>.<namespace>.svc.cluster.local:<port>`. |
| `replica_set` | The first replica set's name; empty when sharded. |
| `port_forward_command` | A port-forward one-liner. |
| `admin_password_secret` | The system users Secret and its database-admin password key. |
| `connection_uri` | The connection string with no credentials. |

## Example

```yaml
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesMongodb
metadata:
  name: prod-mongo
spec:
  namespace:
    value: prod-mongo
  replsets:
    - name: rs0
      size: 3
      resources:
        requests: {cpu: "1", memory: 2Gi}
        limits: {cpu: "2", memory: 4Gi}
      volumeSpec:
        persistentVolumeClaim:
          resources:
            requests: {storage: 100Gi}
  tls:
    mode: requireTLS
```

The presets add zone spreading, keyless GCS backups on GKE, and R2 backups.

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
