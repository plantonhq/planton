# KubernetesMongodb

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

KubernetesMongodbSpec is a Percona Server for MongoDB cluster: the
psmdb.percona.com/v1 PerconaServerMongoDB custom resource, field for field,
as Percona's documentation and its sample `cr.yaml` show it. The Percona
Operator for MongoDB (a KubernetesPerconaMongoOperator) runs it: replica
sets, an optional sharded topology with config servers and mongos routers,
TLS, users and roles, backups with point-in-time recovery, monitoring and
logs.

Start from the essential settings (`crVersion`, the images, `replsets` with
their size, resources and volume, `sharding`, `tls`, `users`, `backup`):
every other setting is one level down, typed and checked the same way.
Settings added in a crVersion only take effect when `crVersion` is at least
that version, and the operator kind must install a chart that serves them.

The apply finishes when the cluster reports ready (`status.state: ready`),
so anything that depends on it (an application, a KubernetesMongodbRestore,
a KubernetesMongodbClusterSync) starts against a database that takes
connections. A paused or unmanaged cluster never reports ready and is not
waited on.

A backup taken at a moment you choose (before a migration) is a
KubernetesMongodbBackup, restoring a backup into the cluster is a
KubernetesMongodbRestore, and migrating a live MongoDB into it is a
KubernetesMongodbClusterSync.

## Example

```yaml
# Full-surface manifest for the offline module proofs (tofu plan, pulumi
# preview, the cross-engine test and the served-schema test). It exercises
# the surface coherently in Percona's own shape: a sharded cluster (two
# shards, config servers, mongos with an exposed Service), per-set mongod
# configuration, hidden and non-voting members, an arbiter-free odd set,
# dedicated journal volumes, cert-manager TLS through a referenced issuer,
# application users and a custom role, PBM backups to a keyless GCS bucket and
# a keyed S3-compatible store with a schedule and point-in-time recovery, PMM
# 3, the log collector, storage scaling, upgrade options pinned off, image pull
# secrets, the finalizers, and every group's ServiceAccount (keyless needs it).
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesMongodb
metadata:
  name: test-mongodb
spec:
  namespace:
    value: test-mongodb-ns
  finalizers:
    - percona.com/delete-psmdb-pods-in-order
    - percona.com/delete-pitr-chunks
  crVersion: 1.24.0
  image: percona/percona-server-mongodb:8.0.38-16
  imagePullPolicy: IfNotPresent
  imagePullSecrets:
    - name:
        value: ghcr-pull-secret
  updateStrategy: SmartUpdate
  upgradeOptions:
    apply: disabled
  replsets:
    - name: rs0
      size: 3
      serviceAccountName:
        value: mongo-backup
      affinity:
        antiAffinityTopologyKey: topology.kubernetes.io/zone
      tolerations:
        - key: dedicated
          operator: Equal
          value: mongo
          effect: NoSchedule
      podDisruptionBudget:
        maxUnavailable: "1"
      resources:
        requests:
          cpu: 500m
          memory: 1Gi
        limits:
          cpu: "2"
          memory: 4Gi
      configuration: |
        operationProfiling:
          mode: slowOp
          slowOpThresholdMs: 200
      volumeSpec:
        persistentVolumeClaim:
          storageClassName:
            value: fast-ssd
          resources:
            requests:
              storage: 20Gi
      journalStorage:
        persistentVolumeClaim:
          resources:
            requests:
              storage: 2Gi
      expose:
        enabled: true
        type: ClusterIP
      hidden:
        enabled: true
        size: 1
        serviceAccountName:
          value: mongo-backup
        volumeSpec:
          persistentVolumeClaim:
            resources:
              requests:
                storage: 20Gi
      nonvoting:
        enabled: true
        size: 1
        serviceAccountName:
          value: mongo-backup
        volumeSpec:
          persistentVolumeClaim:
            resources:
              requests:
                storage: 20Gi
    - name: rs1
      size: 3
      serviceAccountName:
        value: mongo-backup
      resources:
        requests:
          cpu: 500m
          memory: 1Gi
      volumeSpec:
        persistentVolumeClaim:
          resources:
            requests:
              storage: 20Gi
  sharding:
    enabled: true
    configsvrReplSet:
      size: 3
      serviceAccountName:
        value: mongo-backup
      volumeSpec:
        persistentVolumeClaim:
          resources:
            requests:
              storage: 5Gi
    mongos:
      size: 2
      expose:
        type: LoadBalancer
        loadBalancerSourceRanges:
          - 10.0.0.0/8
      resources:
        requests:
          cpu: 250m
          memory: 512Mi
  tls:
    mode: requireTLS
    certValidityDuration: 2160h
    issuerConf:
      name:
        value: mongo-ca
      kind: Issuer
  users:
    - name: app
      db: admin
      passwordSecretRef:
        name:
          value: test-mongodb-app
        key: password
      roles:
        - name: readWrite
          db: appdb
  roles:
    - role: reporting
      db: admin
      privileges:
        - actions: [find]
          resource:
            db: appdb
            collection: orders
  backup:
    enabled: true
    storages:
      gcs:
        type: gcs
        main: true
        gcs:
          bucket:
            value: acme-mongo-backups
          prefix: test-mongodb
          keyless: true
      minio:
        type: s3
        s3:
          bucket: mongo-backups
          region: us-east-1
          endpointUrl: https://minio.example.com:9000
          forcePathStyle: true
          credentialsSecret:
            value: minio-keys
    pitr:
      enabled: true
      oplogSpanMin: 10
      compressionType: zstd
    tasks:
      - name: nightly
        enabled: true
        schedule: "0 3 * * *"
        storageName: gcs
        type: physical
        retention:
          type: count
          count: 7
          deleteFromStorage: true
  pmm:
    enabled: true
    serverHost: pmm.example.com
  logcollector:
    enabled: true
  storageScaling:
    enableVolumeScaling: true
    autoscaling:
      enabled: true
      triggerThresholdPercent: 80
      growthStep: 2Gi
      maxSize: 100Gi
```

## Essential Settings

The settings most deployments decide. Every other setting is listed under Spec Fields, typed and validated the same way.

| Path | Type | Default | What it is |
|---|---|---|---|
| `spec.crVersion` | `string` | `1.24.0` | The operator API version this cluster is written for. |
| `spec.image` | `string` | `percona/percona-server-mongodb:8.3.17-5` | The Percona Server for MongoDB image. |
| `spec.unsafeFlags` | `KubernetesPerconaMongodbApiUnsafeFlags` |  | Turns off the operator's production safety checks one by one (replica set size, mongos size, TLS, the termination grace period, backups on an unhealthy cluster). |
| `spec.replsets` | `[]KubernetesPerconaMongodbApiReplsetSpec` |  | The replica sets. |
| `spec.replsets[].serviceAccountName` | `string \| valueFrom` |  | The ServiceAccount the group's pods run as. |
| `spec.replsets[].resources` | `KubernetesCoreV1ApiResourceRequirements` |  | CPU and memory requests and limits for the group's database container. |
| `spec.replsets[].name` | `string` |  | The replica set's name, which names its pods, Service and StatefulSet. |
| `spec.replsets[].size` | `int32` |  | The number of voting data members. |
| `spec.replsets[].arbiter` | `KubernetesPerconaMongodbApiArbiter` |  | An arbiter: a voting member that holds no data, so an even number of data members still has a majority. |
| `spec.replsets[].expose` | `KubernetesPerconaMongodbApiExposeTogglable` |  | Exposes each member with its own Service (ClusterIP, NodePort or LoadBalancer) so clients outside the cluster can reach the replica set. |
| `spec.replsets[].volumeSpec` | `KubernetesPerconaMongodbApiVolumeSpec` |  | The data volume of each member. |
| `spec.replsets[].volumeSpec.persistentVolumeClaim` | `KubernetesPerconaMongodbApiPVCSpec` |  | A persistent volume claim per member. |
| `spec.replsets[].nonvoting.volumeSpec.persistentVolumeClaim` | `KubernetesPerconaMongodbApiPVCSpec` |  | A persistent volume claim per member. |
| `spec.replsets[].hidden.volumeSpec.persistentVolumeClaim` | `KubernetesPerconaMongodbApiPVCSpec` |  | A persistent volume claim per member. |
| `spec.replsets[].search.storage.persistentVolumeClaim` | `KubernetesPerconaMongodbApiPVCSpec` |  | A persistent volume claim per member. |
| `spec.backup` | `KubernetesPerconaMongodbApiBackupSpec` |  | Backups through Percona Backup for MongoDB (PBM): the storages backups go to, scheduled tasks and point-in-time recovery. |
| `spec.backup.enabled` | `bool` |  | Runs the backup agents. |
| `spec.backup.storages` | `map<string, KubernetesPerconaMongodbApiBackupStorageSpec>` |  | The storages backups go to, by name (the name tasks and restores use). |
| `spec.backup.storages.*.type` | `string` |  | Which storage this is: `s3`, `gcs`, `azure`, `minio`, `oss`, `oci` or `filesystem`. |
| `spec.backup.storages.*.main` | `bool` |  | The main storage: where point-in-time oplog chunks go and where tasks without a storageName write. |
| `spec.backup.storages.*.s3` | `KubernetesPerconaMongodbApiBackupStorageS3Spec` |  | Amazon S3, or an S3-compatible store (Cloudflare R2, MinIO with SigV4). |
| `spec.backup.storages.*.s3.bucket` | `string` |  | The bucket's name. |
| `spec.backup.storages.*.s3.region` | `string` |  | The bucket's region. |
| `spec.backup.storages.*.s3.credentialsSecret` | `string \| valueFrom` |  | A Secret holding keys, under `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` (and `AWS_SESSION_TOKEN` for temporary keys). |
| `spec.backup.storages.*.s3.keyless` | `bool` |  | Authenticates as the pod's workload identity instead of keys: on EKS, the IAM role the pod group's KubernetesServiceAccount assumes through IRSA or EKS Pod Identity (PBM uses the AWS SDK's default credential chain). |
| `spec.backup.storages.*.gcs` | `KubernetesPerconaMongodbApiBackupStorageGCSSpec` |  | Google Cloud Storage. |
| `spec.backup.storages.*.gcs.bucket` | `string \| valueFrom` |  | The bucket's name. |
| `spec.backup.storages.*.gcs.credentialsSecret` | `string \| valueFrom` |  | A Secret holding a service account key, under the keys `GCS_CLIENT_EMAIL` and `GCS_PRIVATE_KEY`. |
| `spec.backup.storages.*.gcs.keyless` | `bool` |  | Authenticates as the pod's workload identity instead of a key: on GKE, the Google service account the pod group's KubernetesServiceAccount is bound to through Workload Identity (PBM uses Application Default Credentials). |
| `spec.backup.tasks` | `[]KubernetesPerconaMongodbApiBackupTaskSpec` |  | Scheduled backups: each a cron schedule, a storage and a type. |
| `spec.backup.tasks[].name` | `string` |  | The task's name. |
| `spec.backup.tasks[].schedule` | `string` |  | When the task runs, as a cron expression in UTC (`0 3 * * *`). |
| `spec.backup.tasks[].storageName` | `string` |  | The storage the task writes to (a key of `backup.storages`). |
| `spec.backup.tasks[].type` | `string` |  | `logical` (a portable dump), `physical` (a copy of the data files, faster for large data), `incremental`, `incremental-base`, or `external` (tech preview upstream, not for production: volume snapshots). |
| `spec.backup.pitr` | `KubernetesPerconaMongodbApiPITRSpec` |  | Point-in-time recovery: the agents stream the oplog to the main storage between backups, so a restore can stop at any second. |
| `spec.backup.pitr.enabled` | `bool` |  | Streams the oplog. |
| `spec.pmm` | `KubernetesPerconaMongodbApiPMMSpec` |  | Monitoring through Percona Monitoring and Management (PMM 3): a pmm-client sidecar in every member that reports to a PMM server. |
| `spec.pmm.enabled` | `bool` |  | Adds the pmm-client sidecar. |
| `spec.pmm.serverHost` | `string` |  | The PMM server's host. |
| `spec.sharding` | `KubernetesPerconaMongodbApiSharding` |  | The sharded topology: config servers, mongos routers and the balancer. |
| `spec.sharding.enabled` | `bool` |  | Makes the cluster sharded: each `spec.replsets` entry becomes a shard. |
| `spec.sharding.configsvrReplSet` | `KubernetesPerconaMongodbApiReplsetSpec` |  | The config server replica set. |
| `spec.sharding.configsvrReplSet.serviceAccountName` | `string \| valueFrom` |  | The ServiceAccount the group's pods run as. |
| `spec.sharding.configsvrReplSet.resources` | `KubernetesCoreV1ApiResourceRequirements` |  | CPU and memory requests and limits for the group's database container. |
| `spec.sharding.configsvrReplSet.name` | `string` |  | The replica set's name, which names its pods, Service and StatefulSet. |
| `spec.sharding.configsvrReplSet.size` | `int32` |  | The number of voting data members. |
| `spec.sharding.configsvrReplSet.arbiter` | `KubernetesPerconaMongodbApiArbiter` |  | An arbiter: a voting member that holds no data, so an even number of data members still has a majority. |
| `spec.sharding.configsvrReplSet.expose` | `KubernetesPerconaMongodbApiExposeTogglable` |  | Exposes each member with its own Service (ClusterIP, NodePort or LoadBalancer) so clients outside the cluster can reach the replica set. |
| `spec.sharding.configsvrReplSet.volumeSpec` | `KubernetesPerconaMongodbApiVolumeSpec` |  | The data volume of each member. |
| `spec.sharding.configsvrReplSet.volumeSpec.persistentVolumeClaim` | `KubernetesPerconaMongodbApiPVCSpec` |  | A persistent volume claim per member. |
| `spec.sharding.configsvrReplSet.nonvoting.volumeSpec.persistentVolumeClaim` | `KubernetesPerconaMongodbApiPVCSpec` |  | A persistent volume claim per member. |
| `spec.sharding.configsvrReplSet.hidden.volumeSpec.persistentVolumeClaim` | `KubernetesPerconaMongodbApiPVCSpec` |  | A persistent volume claim per member. |
| `spec.sharding.configsvrReplSet.search.storage.persistentVolumeClaim` | `KubernetesPerconaMongodbApiPVCSpec` |  | A persistent volume claim per member. |
| `spec.sharding.mongos` | `KubernetesPerconaMongodbApiMongosSpec` |  | The mongos routers. |
| `spec.sharding.mongos.expose` | `KubernetesPerconaMongodbApiMongosExpose` |  | How mongos is exposed: one Service for all routers, or one per router. |
| `spec.sharding.mongos.size` | `int32` |  | The number of mongos routers. |
| `spec.tls` | `KubernetesPerconaMongodbApiTLSSpec` |  | TLS for client and member traffic, and how its certificates are issued. |
| `spec.tls.mode` | `string` |  | `preferTLS` (the operator's default: members use TLS, clients may connect without), `requireTLS` (every connection uses TLS), `allowTLS`, or `disabled` (needs `unsafeFlags.tls`). |
| `spec.users` | `[]KubernetesPerconaMongodbApiUser` |  | Application users the operator creates and keeps in sync. |
| `spec.users[].name` | `string` |  | The user's name. |
| `spec.users[].db` | `string` |  | The authentication database. |
| `spec.users[].roles` | `[]KubernetesPerconaMongodbApiUserRole` |  | The roles granted to the user. |
| `spec.search.storage.persistentVolumeClaim` | `KubernetesPerconaMongodbApiPVCSpec` |  | A persistent volume claim per member. |

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.finalizers` | `[]string` |  |  |  |
| `spec.pause` | `bool` |  |  |  |
| `spec.unmanaged` | `bool` |  |  |  |
| `spec.crVersion` | `string` |  | `1.24.0` |  |
| `spec.platform` | `string` |  |  |  |
| `spec.image` | `string` |  | `percona/percona-server-mongodb:8.3.17-5` |  |
| `spec.imagePullSecrets` | [`[]KubernetesCoreV1ApiLocalObjectReference`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) |  |  |  |
| `spec.allowUnsafeConfigurations` | `bool` |  |  |  |
| `spec.unsafeFlags` | [`KubernetesPerconaMongodbApiUnsafeFlags`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiUnsafeFlags.md) |  |  |  |
| `spec.ignoreLabels` | `[]string` |  |  |  |
| `spec.ignoreAnnotations` | `[]string` |  |  |  |
| `spec.replsets` | [`[]KubernetesPerconaMongodbApiReplsetSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiReplsetSpec.md) | yes |  |  |
| `spec.secrets` | [`KubernetesPerconaMongodbApiSecretsSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiSecretsSpec.md) |  |  |  |
| `spec.backup` | [`KubernetesPerconaMongodbApiBackupSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupSpec.md) |  |  |  |
| `spec.imagePullPolicy` | `string` |  |  |  |
| `spec.pmm` | [`KubernetesPerconaMongodbApiPMMSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPMMSpec.md) |  |  |  |
| `spec.updateStrategy` | `string` |  |  |  |
| `spec.revisionHistoryLimit` | `int32` |  |  |  |
| `spec.upgradeOptions` | [`KubernetesPerconaMongodbApiUpgradeOptions`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiUpgradeOptions.md) |  |  |  |
| `spec.schedulerName` | `string` |  |  |  |
| `spec.clusterServiceDNSSuffix` | `string` |  |  |  |
| `spec.clusterServiceDNSMode` | `string` |  |  |  |
| `spec.sharding` | [`KubernetesPerconaMongodbApiSharding`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiSharding.md) |  |  |  |
| `spec.initImage` | `string` |  |  |  |
| `spec.initContainerSecurityContext` | [`KubernetesCoreV1ApiSecurityContext`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) |  |  |  |
| `spec.multiCluster` | [`KubernetesPerconaMongodbApiMultiCluster`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiMultiCluster.md) |  |  |  |
| `spec.tls` | [`KubernetesPerconaMongodbApiTLSSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiTLSSpec.md) |  |  |  |
| `spec.users` | [`[]KubernetesPerconaMongodbApiUser`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiUser.md) |  |  |  |
| `spec.roles` | [`[]KubernetesPerconaMongodbApiRole`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiRole.md) |  |  |  |
| `spec.enableVolumeExpansion` | `bool` |  |  |  |
| `spec.logcollector` | [`KubernetesPerconaMongodbApiLogCollectorSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiLogCollectorSpec.md) |  |  |  |
| `spec.enableExternalVolumeAutoscaling` | `bool` |  |  |  |
| `spec.storageScaling` | [`KubernetesPerconaMongodbApiStorageScalingSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiStorageScalingSpec.md) |  |  |  |
| `spec.vault` | [`KubernetesPerconaMongodbApiVaultSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiVaultSpec.md) |  |  |  |
| `spec.vpa` | [`KubernetesPerconaMongodbApiVPASpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiVPASpec.md) |  |  |  |
| `spec.search` | [`KubernetesPerconaMongodbApiSearchSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiSearchSpec.md) |  |  |  |
| `spec.defaultRWConcern` | [`KubernetesPerconaMongodbApiDefaultRWConcern`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiDefaultRWConcern.md) |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

The namespace the cluster runs in. A KubernetesNamespace by default.
Every object the operator creates for the cluster lives here, named after
the resource's `metadata.name`: pods `<name>-<replset>-<n>`, the Service
per replica set `<name>-<replset>`, the mongos Service `<name>-mongos`
and the system users Secret `<name>-secrets`.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.finalizers

`[]string`

The cluster's finalizers: what the operator does when the cluster is
deleted. Each is one of:

  - `percona.com/delete-psmdb-pods-in-order`: deletes members in order,
    primary last (the safe teardown of a replica set);
  - `percona.com/delete-psmdb-pvc`: deletes the data volumes and the
    cluster's Secrets. The data is gone for good; keep it off unless the
    cluster is disposable or fully backed up;
  - `percona.com/delete-pitr-chunks`: deletes the point-in-time oplog
    chunks from backup storage.

Leave it unset for `percona.com/delete-psmdb-pods-in-order` alone, which
keeps the volumes after a delete. Listing finalizers replaces that
default, so name it too when you add another.

- rule: {"repeated":{"unique":true,"items":{"string":{"in":["percona.com/delete-psmdb-pods-in-order","percona.com/delete-psmdb-pvc","percona.com/delete-pitr-chunks"]}}}}

### spec.pause

`bool`

Stops the cluster: the operator scales every member to zero and keeps the
volumes. Set it back to false to start the cluster again. A paused
cluster reports `paused`, and its apply does not wait for ready.

### spec.unmanaged

`bool`

Hands the cluster's replica set configuration to someone else: the
operator still runs the pods but does not initialize or reconfigure the
replica set. Used for a multi-cluster deployment where another cluster's
operator manages it. An unmanaged cluster is not waited on.

### spec.crVersion

`string`

The operator API version this cluster is written for. Features newer than
it stay off, and older behavior is kept, so raise it on purpose after the
operator itself is upgraded. Use the version of the operator chart the
KubernetesPerconaMongoOperator installs.

- default: `1.24.0`

### spec.platform

`string` · optional (explicit presence)

The platform the operator tunes for: `kubernetes` or `openshift`.
Detected when unset.

### spec.image

`string`

The Percona Server for MongoDB image. Operator 1.24.0 supports
`percona/percona-server-mongodb:8.3.17-5` (its default for new clusters),
`8.0.38-16` and `7.0.48-25`. Moving to a newer major version is a MongoDB
upgrade: follow Percona's upgrade order (one major version at a time).

- default: `percona/percona-server-mongodb:8.3.17-5`

### spec.imagePullSecrets

[`[]KubernetesCoreV1ApiLocalObjectReference`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md)

Secrets used to pull the cluster's images from a private registry.

Its fields are described once, on the [[]KubernetesCoreV1ApiLocalObjectReference](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) page.

### spec.allowUnsafeConfigurations

`bool`

Deprecated upstream in favor of `unsafeFlags`. When true it turns every
unsafe flag on and forces TLS off. Development only.

### spec.unsafeFlags

[`KubernetesPerconaMongodbApiUnsafeFlags`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiUnsafeFlags.md)

Turns off the operator's production safety checks one by one (replica set
size, mongos size, TLS, the termination grace period, backups on an
unhealthy cluster). Each is for development only.

Its fields are described once, on the [KubernetesPerconaMongodbApiUnsafeFlags](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiUnsafeFlags.md) page.

### spec.ignoreLabels

`[]string`

Label keys the operator leaves alone on the objects it manages, so labels
another tool sets are not removed.

### spec.ignoreAnnotations

`[]string`

Annotation keys the operator leaves alone on the objects it manages.

### spec.replsets

[`[]KubernetesPerconaMongodbApiReplsetSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiReplsetSpec.md) · required

The replica sets. An unsharded cluster has one (by convention `rs0`); a
sharded cluster has one per shard.

Its fields are described once, on the [[]KubernetesPerconaMongodbApiReplsetSpec](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiReplsetSpec.md) page.

- rule: {"repeated":{"minItems":"1"}}

### spec.secrets

[`KubernetesPerconaMongodbApiSecretsSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiSecretsSpec.md)

Names of the Secrets the cluster reads: its system users, TLS
certificates, the internal key file, the encryption key and Vault token.
The operator creates the ones it can (system users with generated
passwords, certificates through cert-manager) when they do not exist.

Its fields are described once, on the [KubernetesPerconaMongodbApiSecretsSpec](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiSecretsSpec.md) page.

### spec.backup

[`KubernetesPerconaMongodbApiBackupSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupSpec.md)

Backups through Percona Backup for MongoDB (PBM): the storages backups go
to, scheduled tasks and point-in-time recovery. A backup agent runs
beside every data-bearing member.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupSpec](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupSpec.md) page.

### spec.imagePullPolicy

`string`

When the kubelet pulls the cluster's images.

### spec.pmm

[`KubernetesPerconaMongodbApiPMMSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPMMSpec.md)

Monitoring through Percona Monitoring and Management (PMM 3): a
pmm-client sidecar in every member that reports to a PMM server.

Its fields are described once, on the [KubernetesPerconaMongodbApiPMMSpec](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPMMSpec.md) page.

### spec.updateStrategy

`string`

How members are updated: `SmartUpdate` (the operator restarts secondaries
first and the primary last, the recommended strategy), `RollingUpdate` or
`OnDelete`.

### spec.revisionHistoryLimit

`int32` · optional (explicit presence)

How many old StatefulSet revisions Kubernetes keeps.

### spec.upgradeOptions

[`KubernetesPerconaMongodbApiUpgradeOptions`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiUpgradeOptions.md)

Automatic version upgrades through Percona's version service. Off unless
`apply` names a version or channel.

Its fields are described once, on the [KubernetesPerconaMongodbApiUpgradeOptions](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiUpgradeOptions.md) page.

### spec.schedulerName

`string`

The scheduler the cluster's pods use.

### spec.clusterServiceDNSSuffix

`string`

The cluster's DNS suffix. Defaults to `svc.cluster.local`.

### spec.clusterServiceDNSMode

`string`

How members address each other: `Internal` (Service DNS names),
`ServiceMesh` (names a service mesh routes) or `External` (the exposed
addresses).

### spec.sharding

[`KubernetesPerconaMongodbApiSharding`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiSharding.md)

The sharded topology: config servers, mongos routers and the balancer.
Off by default.

Its fields are described once, on the [KubernetesPerconaMongodbApiSharding](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiSharding.md) page.

### spec.initImage

`string`

The image of the init container that installs the operator's tools in
each pod. Defaults to the operator's own image.

### spec.initContainerSecurityContext

[`KubernetesCoreV1ApiSecurityContext`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md)

The security context of the init container.

Its fields are described once, on the [KubernetesCoreV1ApiSecurityContext](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) page.

### spec.multiCluster

[`KubernetesPerconaMongodbApiMultiCluster`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiMultiCluster.md)

Joins clusters across Kubernetes clusters with Multi-Cluster Services.

Its fields are described once, on the [KubernetesPerconaMongodbApiMultiCluster](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiMultiCluster.md) page.

### spec.tls

[`KubernetesPerconaMongodbApiTLSSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiTLSSpec.md)

TLS for client and member traffic, and how its certificates are issued.

Its fields are described once, on the [KubernetesPerconaMongodbApiTLSSpec](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiTLSSpec.md) page.

### spec.users

[`[]KubernetesPerconaMongodbApiUser`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiUser.md)

Application users the operator creates and keeps in sync. A user's
password comes from the Secret `passwordSecretRef` names; when that
Secret does not exist the operator generates the password and creates it.

Its fields are described once, on the [[]KubernetesPerconaMongodbApiUser](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiUser.md) page.

### spec.roles

[`[]KubernetesPerconaMongodbApiRole`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiRole.md)

Custom MongoDB roles the operator creates and keeps in sync.

Its fields are described once, on the [[]KubernetesPerconaMongodbApiRole](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiRole.md) page.

### spec.enableVolumeExpansion

`bool`

Deprecated upstream: use `storageScaling.enableVolumeScaling`.

### spec.logcollector

[`KubernetesPerconaMongodbApiLogCollectorSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiLogCollectorSpec.md)

The log collector: a Fluent Bit sidecar that keeps mongod's logs on a
volume (and the logrotate container that rotates them).

Its fields are described once, on the [KubernetesPerconaMongodbApiLogCollectorSpec](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiLogCollectorSpec.md) page.

### spec.enableExternalVolumeAutoscaling

`bool`

Deprecated upstream: use `storageScaling.enableExternalAutoscaling`.

### spec.storageScaling

[`KubernetesPerconaMongodbApiStorageScalingSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiStorageScalingSpec.md)

Volume expansion, shrinking and automatic growth.

Its fields are described once, on the [KubernetesPerconaMongodbApiStorageScalingSpec](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiStorageScalingSpec.md) page.

- rule: Storage autoscaling grows volumes, so it needs enableVolumeScaling.
- rule: Choose one autoscaler: the operator's (autoscaling) or an external one (enableExternalAutoscaling).

### spec.vault

[`KubernetesPerconaMongodbApiVaultSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiVaultSpec.md)

HashiCorp Vault (or OpenBao) as the source of the system users' passwords
and the encryption key.

Its fields are described once, on the [KubernetesPerconaMongodbApiVaultSpec](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiVaultSpec.md) page.

- rule: endpointURL must be a URL, such as https://vault.example.com:8200.

### spec.vpa

[`KubernetesPerconaMongodbApiVPASpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiVPASpec.md)

Vertical Pod Autoscaler recommendations for the cluster's resources.
Needs the VPA installed.

Its fields are described once, on the [KubernetesPerconaMongodbApiVPASpec](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiVPASpec.md) page.

### spec.search

[`KubernetesPerconaMongodbApiSearchSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiSearchSpec.md)

Tech preview upstream, not for production. MongoDB Vector Search
(mongot): one search pod per replica set or shard. Its images are
experimental 8.3 builds.

Its fields are described once, on the [KubernetesPerconaMongodbApiSearchSpec](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiSearchSpec.md) page.

### spec.defaultRWConcern

[`KubernetesPerconaMongodbApiDefaultRWConcern`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiDefaultRWConcern.md)

The cluster-wide default read and write concern the operator sets.

Its fields are described once, on the [KubernetesPerconaMongodbApiDefaultRWConcern](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiDefaultRWConcern.md) page.

## Validation Rules

- `spec.replset_size_is_safe`: A replica set needs an odd size of at least 3, or with an arbiter (arbiter.size 1) an even size of at least 4, so it keeps a majority when a member fails. Set unsafeFlags.replsetSize to run a smaller or even set (development only).
- `spec.replset_names_unique`: Each replica set needs its own name: the operator names its pods, Services and StatefulSets after it.
- `spec.tls_disabled_is_unsafe`: tls.mode disabled sends credentials and data in clear text, and the operator refuses it. Set unsafeFlags.tls to run without TLS (development only), or choose preferTLS or requireTLS.
- `spec.sharding_needs_config_servers_and_mongos`: A sharded cluster needs sharding.configsvrReplSet (the config servers) and sharding.mongos (the routers clients connect to).
- `spec.pmm_mongolog_needs_logcollector`: pmm.querySource mongolog reads queries from mongod's log files, which only the log collector keeps. Enable logcollector, or use querySource profiler.
- `spec.backup_one_main_storage`: With more than one backup storage, mark exactly one main: true. The main storage is where point-in-time recovery writes its oplog chunks and where tasks without a storageName go.
- `spec.backup_task_storage_declared`: A backup task's storageName must name one of backup.storages.
- `spec.keyless_storage_needs_service_accounts`: A keyless backup storage (gcs or s3 with keyless: true, or oci with okeWorkloadIdentity) authenticates as the pods' ServiceAccount, so every pod group that runs the backup agent needs serviceAccountName: each replset, its hidden and nonvoting members when enabled, and sharding.configsvrReplSet when sharding is enabled. Arbiters and mongos run no backup agent.

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesMongodb, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | Namespace the cluster runs in. |
| `status.outputs.cluster_name` | `string` | The PerconaServerMongoDB resource name (`metadata.name`) — every operator-created object derives from it. |
| `status.outputs.service` | `string` | The Service applications connect to: `<name>-mongos` when sharding is enabled, otherwise the first replica set's headless Service (`<name>-<rs>` — drivers discover every member through it). |
| `status.outputs.kube_endpoint` | `string` | In-cluster connection endpoint: `<service>.<namespace>.svc.cluster.local:27017`. For replica-set clusters, connect with `mongodb://<user>:<pass>@<endpoint>/?replicaSet=<rs>` so the driver follows failovers. |
| `status.outputs.replica_set` | `string` | The first replica set's name (the driver's replicaSet parameter). Empty for sharded clusters — mongos needs no replicaSet parameter. |
| `status.outputs.port_forward_command` | `string` | kubectl port-forward one-liner for reaching the database from a workstation. |
| `status.outputs.admin_password_secret` | `KubernetesSecretKey` | The Kubernetes Secret key holding the database-admin password: the system users Secret (`spec.secrets.users`, or the operator's default `<name>-secrets`), key MONGODB_DATABASE_ADMIN_PASSWORD; the paired username key is MONGODB_DATABASE_ADMIN_USER. |
| `status.outputs.admin_password_secret.name` | `string` | The name of the Kubernetes Secret. |
| `status.outputs.admin_password_secret.key` | `string` | The key within the Kubernetes Secret. |
| `status.outputs.connection_uri` | `string` | The cluster's connection string, with no credentials: `mongodb://<kube_endpoint>/?replicaSet=<rs>` for a replica set, or `mongodb://<kube_endpoint>` through mongos for a sharded cluster. A KubernetesMongodbClusterSync reads it as its source URI, and the credentials are added from a Secret, never written here. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.imagePullSecrets[].name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].priorityClassName` | KubernetesPriorityClass | `status.outputs.priority_class_name` |
| `spec.replsets[].serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.replsets[].hookScript.configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].sidecars[].envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].sidecars[].envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].sidecars[].env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].sidecars[].env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].sidecarVolumes[].secret.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].sidecarVolumes[].iscsi.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].sidecarVolumes[].persistentVolumeClaim.claimName` | KubernetesPersistentVolumeClaim | `status.outputs.pvc_name` |
| `spec.replsets[].sidecarVolumes[].rbd.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].sidecarVolumes[].flexVolume.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].sidecarVolumes[].cinder.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].sidecarVolumes[].cephfs.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].sidecarVolumes[].azureFile.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].sidecarVolumes[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].sidecarVolumes[].projected.sources[].secret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].sidecarVolumes[].projected.sources[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].sidecarVolumes[].scaleIO.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].sidecarVolumes[].storageos.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].sidecarVolumes[].csi.nodePublishSecretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].sidecarVolumes[].ephemeral.volumeClaimTemplate.spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].sidecarPVCs[].spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].arbiter.priorityClassName` | KubernetesPriorityClass | `status.outputs.priority_class_name` |
| `spec.replsets[].arbiter.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.replsets[].arbiter.hookScript.configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].arbiter.sidecars[].envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].arbiter.sidecars[].envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].arbiter.sidecars[].env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].arbiter.sidecars[].env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].secret.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].iscsi.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].persistentVolumeClaim.claimName` | KubernetesPersistentVolumeClaim | `status.outputs.pvc_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].rbd.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].flexVolume.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].cinder.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].cephfs.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].azureFile.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].projected.sources[].secret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].projected.sources[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].scaleIO.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].storageos.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].csi.nodePublishSecretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].arbiter.sidecarVolumes[].ephemeral.volumeClaimTemplate.spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].arbiter.sidecarPVCs[].spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].volumeSpec.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].nonvoting.volumeSpec.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].nonvoting.journalStorage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].nonvoting.logStorage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].nonvoting.priorityClassName` | KubernetesPriorityClass | `status.outputs.priority_class_name` |
| `spec.replsets[].nonvoting.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.replsets[].nonvoting.hookScript.configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].nonvoting.sidecars[].envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].nonvoting.sidecars[].envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].nonvoting.sidecars[].env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].nonvoting.sidecars[].env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].secret.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].iscsi.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].persistentVolumeClaim.claimName` | KubernetesPersistentVolumeClaim | `status.outputs.pvc_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].rbd.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].flexVolume.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].cinder.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].cephfs.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].azureFile.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].projected.sources[].secret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].projected.sources[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].scaleIO.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].storageos.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].csi.nodePublishSecretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].nonvoting.sidecarVolumes[].ephemeral.volumeClaimTemplate.spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].nonvoting.sidecarPVCs[].spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].hidden.volumeSpec.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].hidden.journalStorage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].hidden.logStorage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].hidden.priorityClassName` | KubernetesPriorityClass | `status.outputs.priority_class_name` |
| `spec.replsets[].hidden.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.replsets[].hidden.hookScript.configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].hidden.sidecars[].envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].hidden.sidecars[].envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].hidden.sidecars[].env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].hidden.sidecars[].env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].hidden.sidecarVolumes[].secret.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].hidden.sidecarVolumes[].iscsi.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].hidden.sidecarVolumes[].persistentVolumeClaim.claimName` | KubernetesPersistentVolumeClaim | `status.outputs.pvc_name` |
| `spec.replsets[].hidden.sidecarVolumes[].rbd.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].hidden.sidecarVolumes[].flexVolume.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].hidden.sidecarVolumes[].cinder.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].hidden.sidecarVolumes[].cephfs.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].hidden.sidecarVolumes[].azureFile.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].hidden.sidecarVolumes[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].hidden.sidecarVolumes[].projected.sources[].secret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].hidden.sidecarVolumes[].projected.sources[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].hidden.sidecarVolumes[].scaleIO.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].hidden.sidecarVolumes[].storageos.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].hidden.sidecarVolumes[].csi.nodePublishSecretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].hidden.sidecarVolumes[].ephemeral.volumeClaimTemplate.spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].hidden.sidecarPVCs[].spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.replsets[].envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.replsets[].search.storage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].journalStorage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.replsets[].logStorage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.secrets.users` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.secrets.ssl` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.secrets.sslInternal` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.secrets.sslPBM` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.secrets.keyFile` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.secrets.encryptionKey` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.secrets.vault` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.secrets.sse` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.secrets.ldapSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backup.storages.*.s3.credentialsSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backup.storages.*.minio.credentialsSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backup.storages.*.minio.caBundle.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backup.storages.*.gcs.bucket` | GcpGcsBucket | `status.outputs.bucket_name` |
| `spec.backup.storages.*.gcs.credentialsSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backup.storages.*.azure.credentialsSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backup.storages.*.oss.credentialsSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backup.storages.*.oss.serverSideEncryption.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backup.storages.*.oci.credentials.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backup.storages.*.oci.serverSideEncryption.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.backup.hookScript.configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.priorityClassName` | KubernetesPriorityClass | `status.outputs.priority_class_name` |
| `spec.sharding.configsvrReplSet.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.sharding.configsvrReplSet.hookScript.configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.sidecars[].envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.sidecars[].envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.sidecars[].env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.sidecars[].env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].secret.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].iscsi.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].persistentVolumeClaim.claimName` | KubernetesPersistentVolumeClaim | `status.outputs.pvc_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].rbd.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].flexVolume.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].cinder.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].cephfs.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].azureFile.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].projected.sources[].secret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].projected.sources[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].scaleIO.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].storageos.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].csi.nodePublishSecretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.sidecarVolumes[].ephemeral.volumeClaimTemplate.spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.sidecarPVCs[].spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.arbiter.priorityClassName` | KubernetesPriorityClass | `status.outputs.priority_class_name` |
| `spec.sharding.configsvrReplSet.arbiter.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.sharding.configsvrReplSet.arbiter.hookScript.configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecars[].envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecars[].envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecars[].env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecars[].env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].secret.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].iscsi.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].persistentVolumeClaim.claimName` | KubernetesPersistentVolumeClaim | `status.outputs.pvc_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].rbd.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].flexVolume.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].cinder.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].cephfs.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].azureFile.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].projected.sources[].secret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].projected.sources[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].scaleIO.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].storageos.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].csi.nodePublishSecretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarVolumes[].ephemeral.volumeClaimTemplate.spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.arbiter.sidecarPVCs[].spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.volumeSpec.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.nonvoting.volumeSpec.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.nonvoting.journalStorage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.nonvoting.logStorage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.nonvoting.priorityClassName` | KubernetesPriorityClass | `status.outputs.priority_class_name` |
| `spec.sharding.configsvrReplSet.nonvoting.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.sharding.configsvrReplSet.nonvoting.hookScript.configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecars[].envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecars[].envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecars[].env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecars[].env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].secret.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].iscsi.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].persistentVolumeClaim.claimName` | KubernetesPersistentVolumeClaim | `status.outputs.pvc_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].rbd.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].flexVolume.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].cinder.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].cephfs.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].azureFile.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].projected.sources[].secret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].projected.sources[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].scaleIO.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].storageos.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].csi.nodePublishSecretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarVolumes[].ephemeral.volumeClaimTemplate.spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.nonvoting.sidecarPVCs[].spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.hidden.volumeSpec.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.hidden.journalStorage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.hidden.logStorage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.hidden.priorityClassName` | KubernetesPriorityClass | `status.outputs.priority_class_name` |
| `spec.sharding.configsvrReplSet.hidden.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.sharding.configsvrReplSet.hidden.hookScript.configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecars[].envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecars[].envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecars[].env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecars[].env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].secret.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].iscsi.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].persistentVolumeClaim.claimName` | KubernetesPersistentVolumeClaim | `status.outputs.pvc_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].rbd.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].flexVolume.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].cinder.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].cephfs.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].azureFile.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].projected.sources[].secret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].projected.sources[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].scaleIO.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].storageos.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].csi.nodePublishSecretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarVolumes[].ephemeral.volumeClaimTemplate.spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.hidden.sidecarPVCs[].spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.configsvrReplSet.envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.configsvrReplSet.search.storage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.journalStorage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.configsvrReplSet.logStorage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.mongos.priorityClassName` | KubernetesPriorityClass | `status.outputs.priority_class_name` |
| `spec.sharding.mongos.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.sharding.mongos.hookScript.configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.mongos.sidecars[].envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.mongos.sidecars[].envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.sidecars[].env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.mongos.sidecars[].env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.sidecarVolumes[].secret.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.sidecarVolumes[].iscsi.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.sidecarVolumes[].persistentVolumeClaim.claimName` | KubernetesPersistentVolumeClaim | `status.outputs.pvc_name` |
| `spec.sharding.mongos.sidecarVolumes[].rbd.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.sidecarVolumes[].flexVolume.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.sidecarVolumes[].cinder.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.sidecarVolumes[].cephfs.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.sidecarVolumes[].azureFile.secretName` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.sidecarVolumes[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.mongos.sidecarVolumes[].projected.sources[].secret.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.sidecarVolumes[].projected.sources[].configMap.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.mongos.sidecarVolumes[].scaleIO.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.sidecarVolumes[].storageos.secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.sidecarVolumes[].csi.nodePublishSecretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.sidecarVolumes[].ephemeral.volumeClaimTemplate.spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.mongos.sidecarPVCs[].spec.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.sharding.mongos.env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.mongos.env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.sharding.mongos.envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.sharding.mongos.logs.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |
| `spec.tls.issuerConf.name` | KubernetesIssuer | `status.outputs.issuer_name` |
| `spec.tls.issuerConf.name` | KubernetesClusterIssuer | `status.outputs.cluster_issuer_name` |
| `spec.users[].passwordSecretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.logcollector.env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.logcollector.env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.logcollector.envFrom[].configMapRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.logcollector.envFrom[].secretRef.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.logcollector.logrotate.extraConfig.name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.vault.endpointURL` | KubernetesOpenBao | `status.outputs.api_endpoint` |
| `spec.vault.tlsSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.vault.syncUsers.tokenSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.vault.syncUsers.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.search.storage.persistentVolumeClaim.storageClassName` | KubernetesStorageClass | `status.outputs.storage_class_name` |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| KubernetesMongodbBackup | `spec.namespace` | `status.outputs.namespace` |
| KubernetesMongodbBackup | `spec.clusterName` | `status.outputs.cluster_name` |
| KubernetesMongodbClusterSync | `spec.namespace` | `status.outputs.namespace` |
| KubernetesMongodbClusterSync | `spec.clusterName` | `status.outputs.cluster_name` |
| KubernetesMongodbClusterSync | `spec.source.uri` | `status.outputs.connection_uri` |
| KubernetesMongodbRestore | `spec.namespace` | `status.outputs.namespace` |
| KubernetesMongodbRestore | `spec.clusterName` | `status.outputs.cluster_name` |

## See Also

- [Overview](../README.md)
