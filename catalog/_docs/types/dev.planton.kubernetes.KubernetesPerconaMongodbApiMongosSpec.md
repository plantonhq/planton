# KubernetesPerconaMongodbApiMongosSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiMongosSpec is the mongos routers of a sharded
cluster: the processes clients connect to. Faithful to upstream MongosSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `affinity` | [`KubernetesPerconaMongodbApiPodAffinity`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity.md) |  |  |  |
| `topologySpreadConstraints` | [`[]KubernetesCoreV1ApiTopologySpreadConstraint`](dev.planton.kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint.md) |  |  |  |
| `nodeSelector` | `map<string, string>` |  |  |  |
| `tolerations` | [`[]KubernetesCoreV1ApiToleration`](dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) |  |  |  |
| `priorityClassName` | `string \| valueFrom` |  |  | KubernetesPriorityClass (`status.outputs.priority_class_name`) |
| `serviceAccountName` | `string \| valueFrom` |  |  | KubernetesServiceAccount (`status.outputs.service_account_name`) |
| `annotations` | `map<string, string>` |  |  |  |
| `labels` | `map<string, string>` |  |  |  |
| `podDisruptionBudget` | [`KubernetesPerconaMongodbApiPodDisruptionBudgetSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodDisruptionBudgetSpec.md) |  |  |  |
| `terminationGracePeriodSeconds` | `int64` |  |  |  |
| `runtimeClassName` | `string` |  |  |  |
| `hookScript` | [`KubernetesPerconaMongodbApiHookScriptSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiHookScriptSpec.md) |  |  |  |
| `resources` | [`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `sidecars` | [`[]KubernetesCoreV1ApiContainer`](dev.planton.kubernetes.KubernetesCoreV1ApiContainer.md) |  |  |  |
| `sidecarVolumes` | [`[]KubernetesCoreV1ApiVolume`](dev.planton.kubernetes.KubernetesCoreV1ApiVolume.md) |  |  |  |
| `sidecarPVCs` | [`[]KubernetesCoreV1ApiPersistentVolumeClaim`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaim.md) |  |  |  |
| `port` | `int32` |  |  |  |
| `hostPort` | `int32` |  |  |  |
| `setParameter` | [`KubernetesPerconaMongodbApiMongosSpecSetParameter`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosSpecSetParameter.md) |  |  |  |
| `expose` | [`KubernetesPerconaMongodbApiMongosExpose`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosExpose.md) |  |  |  |
| `size` | `int32` |  |  |  |
| `readinessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `livenessProbe` | [`KubernetesPerconaMongodbApiLivenessProbeExtended`](dev.planton.kubernetes.KubernetesPerconaMongodbApiLivenessProbeExtended.md) |  |  |  |
| `podSecurityContext` | [`KubernetesCoreV1ApiPodSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) |  |  |  |
| `containerSecurityContext` | [`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) |  |  |  |
| `configuration` | `string` |  |  |  |
| `env` | [`[]KubernetesCoreV1ApiEnvVar`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md) |  |  |  |
| `envFrom` | [`[]KubernetesCoreV1ApiEnvFromSource`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvFromSource.md) |  |  |  |
| `hostAliases` | [`[]KubernetesCoreV1ApiHostAlias`](dev.planton.kubernetes.KubernetesCoreV1ApiHostAlias.md) |  |  |  |
| `vpa` | [`KubernetesPerconaMongodbApiComponentVPASpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiComponentVPASpec.md) |  |  |  |
| `logs` | [`KubernetesPerconaMongodbApiMongosLogsSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosLogsSpec.md) |  |  |  |

## Field Details

### affinity

[`KubernetesPerconaMongodbApiPodAffinity`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity.md)

Where the group's pods may run. `antiAffinityTopologyKey` spreads members
across a topology (the operator's default is `kubernetes.io/hostname`,
one member per node; `topology.kubernetes.io/zone` spreads them across
zones; `none` turns spreading off). `advanced` takes a full Kubernetes
affinity and replaces the key when set.

Its fields are described once, on the [KubernetesPerconaMongodbApiPodAffinity](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity.md) page.

- rule: antiAffinityTopologyKey must be none, kubernetes.io/hostname, topology.kubernetes.io/zone or topology.kubernetes.io/region; use advanced for any other affinity.

### topologySpreadConstraints

[`[]KubernetesCoreV1ApiTopologySpreadConstraint`](dev.planton.kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint.md)

Kubernetes topology spread constraints for the group's pods, beside or
instead of `affinity`.

Its fields are described once, on the [[]KubernetesCoreV1ApiTopologySpreadConstraint](dev.planton.kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint.md) page.

### nodeSelector

`map<string, string>`

Node labels the group's pods must match.

### tolerations

[`[]KubernetesCoreV1ApiToleration`](dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md)

Taints the group's pods tolerate.

Its fields are described once, on the [[]KubernetesCoreV1ApiToleration](dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) page.

- rule: A toleration with operator Exists matches any value, so it takes no value

### priorityClassName

`string | valueFrom`

The PriorityClass of the group's pods. A KubernetesPriorityClass by
default.

- references: KubernetesPriorityClass (`status.outputs.priority_class_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesPriorityClass, name: <that resource's name>, fieldPath: status.outputs.priority_class_name}}

### serviceAccountName

`string | valueFrom`

The ServiceAccount the group's pods run as. A KubernetesServiceAccount by
default. This is how a pod group gets a cloud identity: on GKE, EKS or
AKS the ServiceAccount's workload identity is what the backup agent uses
for a keyless storage.

- references: KubernetesServiceAccount (`status.outputs.service_account_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesServiceAccount, name: <that resource's name>, fieldPath: status.outputs.service_account_name}}

### annotations

`map<string, string>`

Annotations on the group's pods.

### labels

`map<string, string>`

Labels on the group's pods.

### podDisruptionBudget

[`KubernetesPerconaMongodbApiPodDisruptionBudgetSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodDisruptionBudgetSpec.md)

The PodDisruptionBudget the operator keeps for the group: at most one of
`minAvailable` or `maxUnavailable`.

Its fields are described once, on the [KubernetesPerconaMongodbApiPodDisruptionBudgetSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodDisruptionBudgetSpec.md) page.

- rule: Set minAvailable or maxUnavailable, not both.

### terminationGracePeriodSeconds

`int64` · optional (explicit presence)

Seconds the group's pods get to shut down cleanly. The operator defaults
it to 60 and refuses less than 30 unless
`unsafeFlags.terminationGracePeriod` is set.

### runtimeClassName

`string` · optional (explicit presence)

The RuntimeClass the group's pods run with.

### hookScript

[`KubernetesPerconaMongodbApiHookScriptSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiHookScriptSpec.md)

A script the operator runs in the group's containers before mongod or
mongos starts, inline or from a ConfigMap.

Its fields are described once, on the [KubernetesPerconaMongodbApiHookScriptSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiHookScriptSpec.md) page.

### resources

[`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

CPU and memory requests and limits for the mongos container.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### sidecars

[`[]KubernetesCoreV1ApiContainer`](dev.planton.kubernetes.KubernetesCoreV1ApiContainer.md)

Extra containers the operator adds to each of the group's pods. Each is a
full Kubernetes container.

Its fields are described once, on the [[]KubernetesCoreV1ApiContainer](dev.planton.kubernetes.KubernetesCoreV1ApiContainer.md) page.

### sidecarVolumes

[`[]KubernetesCoreV1ApiVolume`](dev.planton.kubernetes.KubernetesCoreV1ApiVolume.md)

Volumes the sidecars mount.

Its fields are described once, on the [[]KubernetesCoreV1ApiVolume](dev.planton.kubernetes.KubernetesCoreV1ApiVolume.md) page.

- rule: Set at most one of awsElasticBlockStore, azureDisk, azureFile, cephfs, cinder, configMap, csi, downwardAPI, emptyDir, ephemeral, fc, flexVolume, flocker, gcePersistentDisk, gitRepo, glusterfs, hostPath, image, iscsi, nfs, persistentVolumeClaim, photonPersistentDisk, portworxVolume, projected, quobyte, rbd, scaleIO, secret, storageos, vsphereVolume

### sidecarPVCs

[`[]KubernetesCoreV1ApiPersistentVolumeClaim`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaim.md)

Persistent volume claims for the sidecars: each becomes a claim per
member, which a sidecar mounts by the claim's name.

Its fields are described once, on the [[]KubernetesCoreV1ApiPersistentVolumeClaim](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaim.md) page.

### port

`int32`

The port mongos listens on. Defaults to 27017.

### hostPort

`int32`

Binds mongos to this port on its node.

### setParameter

[`KubernetesPerconaMongodbApiMongosSpecSetParameter`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosSpecSetParameter.md)

mongos `setParameter` values.

Its fields are described once, on the [KubernetesPerconaMongodbApiMongosSpecSetParameter](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosSpecSetParameter.md) page.

### expose

[`KubernetesPerconaMongodbApiMongosExpose`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosExpose.md)

How mongos is exposed: one Service for all routers, or one per router.

Its fields are described once, on the [KubernetesPerconaMongodbApiMongosExpose](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosExpose.md) page.

### size

`int32`

The number of mongos routers. Run at least 2 so clients keep a router
during an update or node failure.

### readinessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

Overrides the readiness probe of the group's database container.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### livenessProbe

[`KubernetesPerconaMongodbApiLivenessProbeExtended`](dev.planton.kubernetes.KubernetesPerconaMongodbApiLivenessProbeExtended.md)

Overrides the timing of the liveness probe of the group's database
container.

Its fields are described once, on the [KubernetesPerconaMongodbApiLivenessProbeExtended](dev.planton.kubernetes.KubernetesPerconaMongodbApiLivenessProbeExtended.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### podSecurityContext

[`KubernetesCoreV1ApiPodSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md)

The pod security context of the group's pods.

Its fields are described once, on the [KubernetesCoreV1ApiPodSecurityContext](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) page.

### containerSecurityContext

[`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md)

The security context of the group's database container.

Its fields are described once, on the [KubernetesCoreV1ApiSecurityContext](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) page.

### configuration

`string`

Raw mongos configuration, as the YAML body of a MongoDB configuration
file, which the operator merges into the file it generates.

### env

[`[]KubernetesCoreV1ApiEnvVar`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md)

Environment variables for the group's database container.

Its fields are described once, on the [[]KubernetesCoreV1ApiEnvVar](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md) page.

### envFrom

[`[]KubernetesCoreV1ApiEnvFromSource`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvFromSource.md)

ConfigMaps or Secrets whose keys become environment variables of the
group's database container.

Its fields are described once, on the [[]KubernetesCoreV1ApiEnvFromSource](dev.planton.kubernetes.KubernetesCoreV1ApiEnvFromSource.md) page.

- rule: Set exactly one of configMapRef, secretRef

### hostAliases

[`[]KubernetesCoreV1ApiHostAlias`](dev.planton.kubernetes.KubernetesCoreV1ApiHostAlias.md)

Extra /etc/hosts entries for the group's pods.

Its fields are described once, on the [[]KubernetesCoreV1ApiHostAlias](dev.planton.kubernetes.KubernetesCoreV1ApiHostAlias.md) page.

### vpa

[`KubernetesPerconaMongodbApiComponentVPASpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiComponentVPASpec.md)

Overrides, for this group, the cluster-wide VPA settings under
`spec.vpa`.

Its fields are described once, on the [KubernetesPerconaMongodbApiComponentVPASpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiComponentVPASpec.md) page.

### logs

[`KubernetesPerconaMongodbApiMongosLogsSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosLogsSpec.md)

A volume for mongos logs. Needs the log collector.

Its fields are described once, on the [KubernetesPerconaMongodbApiMongosLogsSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosLogsSpec.md) page.

- rule: The mongos log volume's claim needs its size: set persistentVolumeClaim.resources.requests.storage.

## Used By

- KubernetesMongodb
