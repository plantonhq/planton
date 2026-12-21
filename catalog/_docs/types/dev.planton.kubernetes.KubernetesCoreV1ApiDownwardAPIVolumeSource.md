# KubernetesCoreV1ApiDownwardAPIVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiDownwardAPIVolumeSource represents a volume containing
downward API info. Downward API volumes support ownership management and
SELinux relabeling.

Faithful to upstream core/v1 DownwardAPIVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `items` | [`[]KubernetesCoreV1ApiDownwardAPIVolumeFile`](dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIVolumeFile.md) |  |  |  |
| `defaultMode` | `int32` |  |  |  |
| `defaultUser` | `int64` |  |  |  |

## Field Details

### items

[`[]KubernetesCoreV1ApiDownwardAPIVolumeFile`](dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIVolumeFile.md)

`items` is a list of downward API volume file.

Its fields are described once, on the [[]KubernetesCoreV1ApiDownwardAPIVolumeFile](dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIVolumeFile.md) page.

### defaultMode

`int32` · optional (explicit presence)

Optional: mode bits to use on created files by default. Must be a Optional:
mode bits used to set permissions on created files by default. Must be an
octal value between 0000 and 0777 or a decimal value between 0 and 511.
YAML accepts both octal and decimal values, JSON requires decimal values
for mode bits. Defaults to 0644. Directories within the path are not
affected by this setting. This might be in conflict with other options that
affect the file mode, like fsGroup, and the result can be other mode bits
set.

### defaultUser

`int64` · optional (explicit presence)

defaultUser is Optional: The owner UID of the created files by default. The
defaultUser field is only used as a fallback when the item-level user field
is unset. (Alpha) This field requires the AtomicWriteVolumeUserFields
feature gate to be enabled.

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
