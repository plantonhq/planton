# KubernetesPerconaMongodbApiSearchSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiSearchSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiSearchSpec is MongoDB Vector Search (mongot),
cluster-wide. Tech preview upstream, not for production: its images are
experimental 8.3 builds. Faithful to upstream SearchSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `enabled` | `bool` |  |  |  |
| `image` | `string` |  |  |  |
| `imagePullPolicy` | `string` |  |  |  |
| `configuration` | `string` |  |  |  |
| `size` | `int32` |  |  |  |
| `storage` | [`KubernetesPerconaMongodbApiVolumeSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiVolumeSpec.md) |  |  |  |
| `resources` | [`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `jvmFlags` | `[]string` |  |  |  |
| `affinity` | [`KubernetesPerconaMongodbApiPodAffinity`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity.md) |  |  |  |
| `nodeSelector` | `map<string, string>` |  |  |  |
| `tolerations` | [`[]KubernetesCoreV1ApiToleration`](dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) |  |  |  |
| `annotations` | `map<string, string>` |  |  |  |
| `labels` | `map<string, string>` |  |  |  |
| `containerSecurityContext` | [`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) |  |  |  |
| `podSecurityContext` | [`KubernetesCoreV1ApiPodSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) |  |  |  |
| `livenessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `readinessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |

## Field Details

### enabled

`bool`

Enabled is the cluster-wide on/off switch. When true, the operator
deploys one mongot StatefulSet per replset (non-sharded) or per
shard (sharded), wires mongod and mongos to it, and provisions the
searchCoordinator user.

### image

`string`

Image is the Percona mongot container image. Required when Enabled
is true. Applies to every mongot pod in the cluster.

### imagePullPolicy

`string`

ImagePullPolicy is the pull policy for the mongot image. Applies
to every mongot pod in the cluster.

### configuration

`string`

Configuration is raw mongot YAML merged on top of the
operator-generated mongot.conf. Applies to every mongot pod in
the cluster.

### size

`int32`

Size is the cluster-wide default number of mongot pods per
replset/shard. v1 only supports size: 1. Per-replset overrides
are accepted (for forward compatibility) but every effective
value must equal 1.

### storage

[`KubernetesPerconaMongodbApiVolumeSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiVolumeSpec.md)

Storage is the cluster-wide default PVC spec for mongot data.
Per-replset override is allowed.

Its fields are described once, on the [KubernetesPerconaMongodbApiVolumeSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiVolumeSpec.md) page.

### resources

[`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

Resources is the cluster-wide default CPU/memory request and
limits for mongot. Per-replset override is allowed.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### jvmFlags

`[]string`

JVMFlags is the cluster-wide default extra JVM flags for mongot.
The operator sets the JVM max heap to 50% of the effective
resources.memory if no -Xmx flag is set here. Per-replset
override is allowed.

### affinity

[`KubernetesPerconaMongodbApiPodAffinity`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity.md)

Affinity is the cluster-wide default pod affinity. Per-replset
override replaces the cluster-wide value for that shard's mongot.

Its fields are described once, on the [KubernetesPerconaMongodbApiPodAffinity](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity.md) page.

- rule: antiAffinityTopologyKey must be none, kubernetes.io/hostname, topology.kubernetes.io/zone or topology.kubernetes.io/region; use advanced for any other affinity.

### nodeSelector

`map<string, string>`

NodeSelector is the cluster-wide default. Per-replset override
replaces (does not merge with) the cluster-wide value.

### tolerations

[`[]KubernetesCoreV1ApiToleration`](dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md)

Tolerations is the cluster-wide default. Per-replset override
replaces the cluster-wide value.

Its fields are described once, on the [[]KubernetesCoreV1ApiToleration](dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) page.

- rule: A toleration with operator Exists matches any value, so it takes no value

### annotations

`map<string, string>`

Annotations is the cluster-wide default. Per-replset override
replaces the cluster-wide value.

### labels

`map<string, string>`

Labels is the cluster-wide default. Per-replset override replaces
the cluster-wide value.

### containerSecurityContext

[`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md)

ContainerSecurityContext is the cluster-wide default. Per-replset
override replaces the cluster-wide value.

Its fields are described once, on the [KubernetesCoreV1ApiSecurityContext](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) page.

### podSecurityContext

[`KubernetesCoreV1ApiPodSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md)

PodSecurityContext is the cluster-wide default. Per-replset
override replaces the cluster-wide value.

Its fields are described once, on the [KubernetesCoreV1ApiPodSecurityContext](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) page.

### livenessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

LivenessProbe overrides the mongot container liveness probe. Timing
fields (initialDelaySeconds, periodSeconds, timeoutSeconds,
successThreshold, failureThreshold) are applied as set. When no
probe handler (httpGet/exec/tcpSocket/grpc) is specified, the
operator keeps its default HTTP /health check. Applies to every
mongot pod in the cluster.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### readinessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

ReadinessProbe overrides the mongot container readiness probe. It
behaves like LivenessProbe: timing fields are applied as set, and
the operator's default HTTP /health check is kept when no handler
is specified. Applies to every mongot pod in the cluster.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

## Used By

- KubernetesMongodb
