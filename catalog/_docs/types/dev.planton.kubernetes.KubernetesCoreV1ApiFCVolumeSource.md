# KubernetesCoreV1ApiFCVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiFCVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiFCVolumeSource: Represents a Fibre Channel volume. Fibre
Channel volumes can only be mounted as read/write once. Fibre Channel volumes
support ownership management and SELinux relabeling.

Faithful to upstream core/v1 FCVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `targetWWNs` | `[]string` |  |  |  |
| `lun` | `int32` |  |  |  |
| `fsType` | `string` |  |  |  |
| `readOnly` | `bool` |  |  |  |
| `wwids` | `[]string` |  |  |  |

## Field Details

### targetWWNs

`[]string`

targetWWNs is Optional: FC target worldwide names (WWNs)

### lun

`int32` · optional (explicit presence)

lun is Optional: FC target lun number.

### fsType

`string`

fsType is the filesystem type to mount. Must be a filesystem type supported
by the host operating system. Ex. "ext4", "xfs", "ntfs". Implicitly
inferred to be "ext4" if unspecified.

### readOnly

`bool`

readOnly is Optional: Defaults to false (read/write). ReadOnly here will
force the ReadOnly setting in VolumeMounts.

### wwids

`[]string`

wwids Optional: FC volume world wide identifiers (wwids) Either wwids or
combination of targetWWNs and lun must be set, but not both simultaneously.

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
