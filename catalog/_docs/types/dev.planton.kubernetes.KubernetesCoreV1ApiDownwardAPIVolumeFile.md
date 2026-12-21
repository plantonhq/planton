# KubernetesCoreV1ApiDownwardAPIVolumeFile

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIVolumeFile` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiDownwardAPIVolumeFile represents information to create the
file containing the pod field.

Faithful to upstream core/v1 DownwardAPIVolumeFile.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `path` | `string` | yes |  |  |
| `fieldRef` | [`KubernetesCoreV1ApiObjectFieldSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiObjectFieldSelector.md) |  |  |  |
| `resourceFieldRef` | [`KubernetesCoreV1ApiResourceFieldSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceFieldSelector.md) |  |  |  |
| `mode` | `int32` |  |  |  |
| `user` | `int64` |  |  |  |

## Field Details

### path

`string` · required

Required: Path is  the relative path name of the file to be created. Must
not be absolute or contain the '..' path. Must be utf-8 encoded. The first
item of the relative path must not start with '..'.

- rule: {"string":{"minLen":"1"}}

### fieldRef

[`KubernetesCoreV1ApiObjectFieldSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiObjectFieldSelector.md)

Required: Selects a field of the pod: only annotations, labels, name,
namespace and uid are supported.

Its fields are described once, on the [KubernetesCoreV1ApiObjectFieldSelector](dev.planton.kubernetes.KubernetesCoreV1ApiObjectFieldSelector.md) page.

### resourceFieldRef

[`KubernetesCoreV1ApiResourceFieldSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceFieldSelector.md)

Selects a resource of the container: only resources limits and requests
(limits.cpu, limits.memory, requests.cpu and requests.memory) are currently
supported.

Its fields are described once, on the [KubernetesCoreV1ApiResourceFieldSelector](dev.planton.kubernetes.KubernetesCoreV1ApiResourceFieldSelector.md) page.

### mode

`int32` · optional (explicit presence)

Optional: mode bits used to set permissions on this file, must be an octal
value between 0000 and 0777 or a decimal value between 0 and 511. YAML
accepts both octal and decimal values, JSON requires decimal values for
mode bits. If not specified, the volume defaultMode will be used. This
might be in conflict with other options that affect the file mode, like
fsGroup, and the result can be other mode bits set.

### user

`int64` · optional (explicit presence)

user is Optional: The owner UID of the created file. If specified, the
item-level user field takes precedence over defaultUser. (Alpha) This field
requires the AtomicWriteVolumeUserFields feature gate to be enabled.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesMongodb
- KubernetesStatefulSet
