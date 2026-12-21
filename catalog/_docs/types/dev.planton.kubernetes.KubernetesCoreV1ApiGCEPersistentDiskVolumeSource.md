# KubernetesCoreV1ApiGCEPersistentDiskVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiGCEPersistentDiskVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiGCEPersistentDiskVolumeSource: Represents a Persistent
Disk resource in Google Compute Engine.

A GCE PD must exist before mounting to a container. The disk must also be in
the same GCE project and zone as the kubelet. A GCE PD can only be mounted as
read/write once or read-only many times. GCE PDs support ownership management
and SELinux relabeling.

Faithful to upstream core/v1 GCEPersistentDiskVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `pdName` | `string` | yes |  |  |
| `fsType` | `string` |  |  |  |
| `partition` | `int32` |  |  |  |
| `readOnly` | `bool` |  |  |  |

## Field Details

### pdName

`string` · required

pdName is unique name of the PD resource in GCE. Used to identify the disk
in GCE. More info:
https://kubernetes.io/docs/concepts/storage/volumes#gcepersistentdisk

- rule: {"string":{"minLen":"1"}}

### fsType

`string`

fsType is filesystem type of the volume that you want to mount. Tip: Ensure
that the filesystem type is supported by the host operating system.
Examples: "ext4", "xfs", "ntfs". Implicitly inferred to be "ext4" if
unspecified. More info:
https://kubernetes.io/docs/concepts/storage/volumes#gcepersistentdisk

### partition

`int32`

partition is the partition in the volume that you want to mount. If
omitted, the default is to mount by volume name. Examples: For volume
/dev/sda1, you specify the partition as "1". Similarly, the volume
partition for /dev/sda is "0" (or you can leave the property empty). More
info: https://kubernetes.io/docs/concepts/storage/volumes#gcepersistentdisk

### readOnly

`bool`

readOnly here will force the ReadOnly setting in VolumeMounts. Defaults to
false. More info:
https://kubernetes.io/docs/concepts/storage/volumes#gcepersistentdisk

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
