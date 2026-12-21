# KubernetesCoreV1ApiAWSElasticBlockStoreVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiAWSElasticBlockStoreVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiAWSElasticBlockStoreVolumeSource: Represents a Persistent
Disk resource in AWS.

An AWS EBS disk must exist before mounting to a container. The disk must also
be in the same AWS zone as the kubelet. An AWS EBS disk can only be mounted
as read/write once. AWS EBS volumes support ownership management and SELinux
relabeling.

Faithful to upstream core/v1 AWSElasticBlockStoreVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `volumeID` | `string` | yes |  |  |
| `fsType` | `string` |  |  |  |
| `partition` | `int32` |  |  |  |
| `readOnly` | `bool` |  |  |  |

## Field Details

### volumeID

`string` · required

volumeID is unique ID of the persistent disk resource in AWS (Amazon EBS
volume). More info:
https://kubernetes.io/docs/concepts/storage/volumes#awselasticblockstore

- rule: {"string":{"minLen":"1"}}

### fsType

`string`

fsType is the filesystem type of the volume that you want to mount. Tip:
Ensure that the filesystem type is supported by the host operating system.
Examples: "ext4", "xfs", "ntfs". Implicitly inferred to be "ext4" if
unspecified. More info:
https://kubernetes.io/docs/concepts/storage/volumes#awselasticblockstore

### partition

`int32`

partition is the partition in the volume that you want to mount. If
omitted, the default is to mount by volume name. Examples: For volume
/dev/sda1, you specify the partition as "1". Similarly, the volume
partition for /dev/sda is "0" (or you can leave the property empty).

### readOnly

`bool`

readOnly value true will force the readOnly setting in VolumeMounts. More
info:
https://kubernetes.io/docs/concepts/storage/volumes#awselasticblockstore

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
