# KubernetesMongodbClusterSync

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

KubernetesMongodbClusterSyncSpec copies a live MongoDB into a Percona
Server for MongoDB cluster and keeps it in sync: the psmdb.percona.com/v1
PerconaServerMongoDBClusterSync custom resource, field for field. The
operator runs Percona ClusterSync for MongoDB (PCSM) against the target.

The resource existing is what runs the sync. The operator creates the
`clustersync-<name>` user on the target, starts PCSM, and copies the
source's data, then follows its changes. Set `mode: paused` to hold it (for
example during a cutover window) and `mode: finalized` to build the indexes
and end it; finalizing is one-way. Deleting the resource stops the sync and
releases the target: the data copied so far stays on the target (without
the indexes only finalizing builds), the source is untouched, the
`clustersync-<name>` user stays on the target, and creating it again starts
a fresh copy.

A sync starts or resumes only while no backup or restore runs on the
target, and backups wait while a sync holds the target. PCSM's TLS to the
target, its probes and its default spreading need the target at crVersion
1.24.0.

## Example

```yaml
# Full-surface manifest for the offline module proofs: a two-instance sync
# (active and standby, with its disruption budget) from a MongoDB outside the
# catalog, excluding two namespaces, with PCSM's logging, pod placement,
# hardened contexts, probes and an extra PCSM setting through env.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesMongodbClusterSync
metadata:
  name: test-sync
spec:
  namespace:
    value: test-mongodb-ns
  clusterName:
    value: test-mongodb
  source:
    uri:
      value: mongodb://legacy-mongo-0.legacy.example.com:27017,legacy-mongo-1.legacy.example.com:27017/?replicaSet=rs0
    credentialsSecret:
      value: legacy-mongo-sync-user
  mode: running
  size: 2
  podDisruptionBudget:
    maxUnavailable: "1"
  excludeNamespaces:
    - admin.system
    - analytics.scratch
  pcsmConfig:
    logLevel: info
    logJSON: true
  imagePullPolicy: IfNotPresent
  resources:
    requests:
      cpu: 500m
      memory: 1Gi
    limits:
      cpu: "2"
      memory: 4Gi
  affinity:
    antiAffinityTopologyKey: kubernetes.io/hostname
  nodeSelector:
    workload: migration
  tolerations:
    - key: dedicated
      operator: Equal
      value: migration
      effect: NoSchedule
  podSecurityContext:
    runAsNonRoot: true
  containerSecurityContext:
    allowPrivilegeEscalation: false
  livenessProbe:
    periodSeconds: 30
  env:
    - name: PCSM_CLONE_NUM_PARALLEL_COLLECTIONS
      value: "4"
  labels:
    team: platform
```

## Essential Settings

The settings most deployments decide. Every other setting is listed under Spec Fields, typed and validated the same way.

| Path | Type | Default | What it is |
|---|---|---|---|
| `spec.clusterName` | `string \| valueFrom` |  | The target cluster the data is copied into. |
| `spec.source` | `KubernetesPerconaMongodbApiClusterSyncSource` |  | The MongoDB to copy from. |
| `spec.source.uri` | `string \| valueFrom` |  | The source's connection string, without credentials (`mongodb://host1:27017,host2:27017/?replicaSet=rs0`). |
| `spec.source.credentialsSecret` | `string \| valueFrom` |  | A Secret in the sync's namespace holding the source user's `username` and `password`. |
| `spec.mode` | `string` |  | `running` (the default: copy and follow changes), `paused` (hold, for a cutover window) or `finalized` (build the indexes and end the sync; one-way). |

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`), KubernetesMongodb (`status.outputs.namespace`) |
| `spec.clusterName` | `string \| valueFrom` | yes |  | KubernetesMongodb (`status.outputs.cluster_name`) |
| `spec.image` | `string` |  | `percona/percona-clustersync-mongodb:1.1.1` |  |
| `spec.size` | `int32` |  |  |  |
| `spec.imagePullPolicy` | `string` |  |  |  |
| `spec.imagePullSecrets` | [`[]KubernetesCoreV1ApiLocalObjectReference`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) |  |  |  |
| `spec.resources` | [`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `spec.nodeSelector` | `map<string, string>` |  |  |  |
| `spec.tolerations` | [`[]KubernetesCoreV1ApiToleration`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) |  |  |  |
| `spec.affinity` | [`KubernetesPerconaMongodbApiPodAffinity`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity.md) |  |  |  |
| `spec.annotations` | `map<string, string>` |  |  |  |
| `spec.labels` | `map<string, string>` |  |  |  |
| `spec.runtimeClassName` | `string` |  |  |  |
| `spec.containerSecurityContext` | [`KubernetesCoreV1ApiSecurityContext`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) |  |  |  |
| `spec.podSecurityContext` | [`KubernetesCoreV1ApiPodSecurityContext`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) |  |  |  |
| `spec.livenessProbe` | [`KubernetesCoreV1ApiProbe`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `spec.readinessProbe` | [`KubernetesCoreV1ApiProbe`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `spec.podDisruptionBudget` | [`KubernetesPerconaMongodbApiPodDisruptionBudgetSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPodDisruptionBudgetSpec.md) |  |  |  |
| `spec.source` | [`KubernetesPerconaMongodbApiClusterSyncSource`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiClusterSyncSource.md) | yes |  |  |
| `spec.excludeNamespaces` | `[]string` |  |  |  |
| `spec.mode` | `string` |  |  |  |
| `spec.pcsmConfig` | [`KubernetesPerconaMongodbApiClusterSyncPCSMConfig`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiClusterSyncPCSMConfig.md) |  |  |  |
| `spec.env` | [`[]KubernetesCoreV1ApiEnvVar`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md) |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

The namespace the sync runs in: the target cluster's, which the operator
requires. A KubernetesNamespace by default; reference the
KubernetesMongodb (its `namespace` output) to put the sync beside its
cluster by construction.

- references: KubernetesNamespace (`spec.name`), KubernetesMongodb (`status.outputs.namespace`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.clusterName

`string | valueFrom` · required

The target cluster the data is copied into. A KubernetesMongodb by
default (its `cluster_name`).

- references: KubernetesMongodb (`status.outputs.cluster_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesMongodb, name: <that resource's name>, fieldPath: status.outputs.cluster_name}}

### spec.image

`string`

The PCSM image.

- default: `percona/percona-clustersync-mongodb:1.1.1`

### spec.size

`int32`

PCSM instances. More than one forms an active and standby group that
elects a leader through a lease on the target.

### spec.imagePullPolicy

`string`

When the kubelet pulls the image.

### spec.imagePullSecrets

[`[]KubernetesCoreV1ApiLocalObjectReference`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md)

Secrets used to pull the image.

Its fields are described once, on the [[]KubernetesCoreV1ApiLocalObjectReference](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) page.

### spec.resources

[`KubernetesCoreV1ApiResourceRequirements`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

The PCSM container's CPU and memory.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### spec.nodeSelector

`map<string, string>`

Node labels the PCSM pods must match.

### spec.tolerations

[`[]KubernetesCoreV1ApiToleration`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md)

Taints the PCSM pods tolerate.

Its fields are described once, on the [[]KubernetesCoreV1ApiToleration](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) page.

- rule: A toleration with operator Exists matches any value, so it takes no value

### spec.affinity

[`KubernetesPerconaMongodbApiPodAffinity`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity.md)

Where the PCSM pods may run.

Its fields are described once, on the [KubernetesPerconaMongodbApiPodAffinity](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity.md) page.

- rule: antiAffinityTopologyKey must be none, kubernetes.io/hostname, topology.kubernetes.io/zone or topology.kubernetes.io/region; use advanced for any other affinity.

### spec.annotations

`map<string, string>`

Annotations on the PCSM pods.

### spec.labels

`map<string, string>`

Labels on the PCSM pods.

### spec.runtimeClassName

`string` · optional (explicit presence)

The PCSM pods' RuntimeClass.

### spec.containerSecurityContext

[`KubernetesCoreV1ApiSecurityContext`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md)

The PCSM container's security context.

Its fields are described once, on the [KubernetesCoreV1ApiSecurityContext](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) page.

### spec.podSecurityContext

[`KubernetesCoreV1ApiPodSecurityContext`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md)

The PCSM pods' security context.

Its fields are described once, on the [KubernetesCoreV1ApiPodSecurityContext](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) page.

### spec.livenessProbe

[`KubernetesCoreV1ApiProbe`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

Overrides the PCSM container's liveness probe.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### spec.readinessProbe

[`KubernetesCoreV1ApiProbe`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

Overrides the PCSM container's readiness probe.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### spec.podDisruptionBudget

[`KubernetesPerconaMongodbApiPodDisruptionBudgetSpec`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPodDisruptionBudgetSpec.md)

PodDisruptionBudget is only applied when size > 1; it defaults to
maxUnavailable=1 so a drain cannot evict the whole group at once.

Its fields are described once, on the [KubernetesPerconaMongodbApiPodDisruptionBudgetSpec](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiPodDisruptionBudgetSpec.md) page.

- rule: Set minAvailable or maxUnavailable, not both.

### spec.source

[`KubernetesPerconaMongodbApiClusterSyncSource`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiClusterSyncSource.md) · required

The MongoDB to copy from.

Its fields are described once, on the [KubernetesPerconaMongodbApiClusterSyncSource](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiClusterSyncSource.md) page.

- rule: {"required":true}

### spec.excludeNamespaces

`[]string`

MongoDB namespaces the sync skips, each a database (`analytics`) or a
collection (`orders.audit_log`). PCSM reads the list when the sync
starts, so a change to it reaches only a sync started after it.

### spec.mode

`string`

`running` (the default: copy and follow changes), `paused` (hold, for a
cutover window) or `finalized` (build the indexes and end the sync;
one-way).

The cutover: stop writes to the source, wait until the sync's
`status.lagTimeSeconds` reaches 0, set `finalized`, then point
applications at the target (a KubernetesMongodb's `connection_uri`).

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["paused","running","finalized"]}}

### spec.pcsmConfig

[`KubernetesPerconaMongodbApiClusterSyncPCSMConfig`](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiClusterSyncPCSMConfig.md)

PCSM's logging.

Its fields are described once, on the [KubernetesPerconaMongodbApiClusterSyncPCSMConfig](../../../_docs/types/dev.planton.kubernetes.KubernetesPerconaMongodbApiClusterSyncPCSMConfig.md) page.

### spec.env

[`[]KubernetesCoreV1ApiEnvVar`](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md)

Environment variables for the PCSM container: PCSM's `PCSM_*` settings
that have no field here.

Its fields are described once, on the [[]KubernetesCoreV1ApiEnvVar](../../../_docs/types/dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md) page.

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesMongodbClusterSync, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | The namespace the sync runs in: the target cluster's. |
| `status.outputs.cluster_sync_name` | `string` | The PerconaServerMongoDBClusterSync object (its metadata.name). Its status reports the state, the lag and the initial copy's progress: `kubectl get perconaservermongodbclustersync <this> -n <namespace>`. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.namespace` | KubernetesMongodb | `status.outputs.namespace` |
| `spec.clusterName` | KubernetesMongodb | `status.outputs.cluster_name` |
| `spec.imagePullSecrets[].name` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.source.uri` | KubernetesMongodb | `status.outputs.connection_uri` |
| `spec.source.credentialsSecret` | KubernetesSecret | `status.outputs.secret_name` |
| `spec.env[].valueFrom.configMapKeyRef.name` | KubernetesConfigMap | `status.outputs.configmap_name` |
| `spec.env[].valueFrom.secretKeyRef.name` | KubernetesSecret | `status.outputs.secret_name` |

## See Also

- [Overview](../README.md)
