# KubernetesCoreV1ApiEmptyDirVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiEmptyDirVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiEmptyDirVolumeSource: Represents an empty directory for a
pod. Empty directory volumes support ownership management and SELinux
relabeling.

Faithful to upstream core/v1 EmptyDirVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `medium` | `string` |  |  |  |
| `sizeLimit` | `string` |  |  |  |
| `mode` | `int32` |  |  |  |

## Field Details

### medium

`string` · optional (explicit presence)

medium represents what type of storage medium should back this directory.
The default is "" which means to use the node's default medium. Must be an
empty string (default) or Memory. More info:
https://kubernetes.io/docs/concepts/storage/volumes#emptydir

- rule: {"string":{"pattern":"^(Memory|HugePages(-[0-9]+[KMGTPE]i)?)?$"}}

### sizeLimit

`string` · optional (explicit presence)

sizeLimit is the total amount of local storage required for this EmptyDir
volume. The size limit is also applicable for memory medium. The maximum
usage on memory medium EmptyDir would be the minimum value between the
SizeLimit specified here and the sum of memory limits of all containers in
a pod. The default is nil which means that the limit is undefined. More
info: https://kubernetes.io/docs/concepts/storage/volumes#emptydir

- rule: {"string":{"pattern":"^(\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))(([KMGTPE]i)|[numkMGTPE]|([eE](\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))))?$"}}

### mode

`int32` · optional (explicit presence)

mode specifies the permission bits for the emptyDir directory, in numeric
notation (e.g., 0755, 01777). Must be a value between 0000 and 01777. If
not specified, defaults to 0777. This might be in conflict with other
options that affect the file mode, like fsGroup. If fsGroup is specified,
the fsGroup permissions will override the mode specified here. This field
has no effect on Windows. This field is alpha and requires
EmptyDirVolumeMode featuregate to be enabled.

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
