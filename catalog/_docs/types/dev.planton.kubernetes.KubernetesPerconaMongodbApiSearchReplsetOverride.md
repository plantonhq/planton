# KubernetesPerconaMongodbApiSearchReplsetOverride

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiSearchReplsetOverride` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiSearchReplsetOverride replaces, for one replica
set's mongot, cluster-wide `spec.search` settings. Tech preview upstream,
not for production. Faithful to upstream SearchReplsetOverride.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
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

## Field Details

### size

`int32` · optional (explicit presence)

Replaces, for this replica set's mongot, the cluster-wide `search.size`.

### storage

[`KubernetesPerconaMongodbApiVolumeSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiVolumeSpec.md)

Replaces, for this replica set's mongot, the cluster-wide
`search.storage`.

Its fields are described once, on the [KubernetesPerconaMongodbApiVolumeSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiVolumeSpec.md) page.

### resources

[`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

Replaces, for this replica set's mongot, the cluster-wide
`search.resources`.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### jvmFlags

`[]string`

Replaces, for this replica set's mongot, the cluster-wide
`search.jvmFlags`.

### affinity

[`KubernetesPerconaMongodbApiPodAffinity`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity.md)

Replaces, for this replica set's mongot, the cluster-wide
`search.affinity`.

Its fields are described once, on the [KubernetesPerconaMongodbApiPodAffinity](dev.planton.kubernetes.KubernetesPerconaMongodbApiPodAffinity.md) page.

- rule: antiAffinityTopologyKey must be none, kubernetes.io/hostname, topology.kubernetes.io/zone or topology.kubernetes.io/region; use advanced for any other affinity.

### nodeSelector

`map<string, string>`

Replaces, for this replica set's mongot, the cluster-wide
`search.nodeSelector`.

### tolerations

[`[]KubernetesCoreV1ApiToleration`](dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md)

Replaces, for this replica set's mongot, the cluster-wide
`search.tolerations`.

Its fields are described once, on the [[]KubernetesCoreV1ApiToleration](dev.planton.kubernetes.KubernetesCoreV1ApiToleration.md) page.

- rule: A toleration with operator Exists matches any value, so it takes no value

### annotations

`map<string, string>`

Replaces, for this replica set's mongot, the cluster-wide
`search.annotations`.

### labels

`map<string, string>`

Replaces, for this replica set's mongot, the cluster-wide
`search.labels`.

### containerSecurityContext

[`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md)

Replaces, for this replica set's mongot, the cluster-wide
`search.containerSecurityContext`.

Its fields are described once, on the [KubernetesCoreV1ApiSecurityContext](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) page.

### podSecurityContext

[`KubernetesCoreV1ApiPodSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md)

Replaces, for this replica set's mongot, the cluster-wide
`search.podSecurityContext`.

Its fields are described once, on the [KubernetesCoreV1ApiPodSecurityContext](dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext.md) page.

## Used By

- KubernetesMongodb
