# KubernetesCoreV1ApiAzureDiskVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiAzureDiskVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiAzureDiskVolumeSource: AzureDisk represents an Azure Data
Disk mount on the host and bind mount to the pod.

Faithful to upstream core/v1 AzureDiskVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `diskName` | `string` | yes |  |  |
| `diskURI` | `string` | yes |  |  |
| `cachingMode` | `string` |  |  |  |
| `fsType` | `string` |  |  |  |
| `readOnly` | `bool` |  |  |  |
| `kind` | `string` |  |  |  |

## Field Details

### diskName

`string` · required

diskName is the Name of the data disk in the blob storage.

- rule: {"string":{"minLen":"1"}}

### diskURI

`string` · required

diskURI is the URI of data disk in the blob storage.

- rule: {"string":{"minLen":"1"}}

### cachingMode

`string` · optional (explicit presence)

cachingMode is the Host Caching mode: None, Read Only, Read Write.

- rule: {"string":{"in":["None","ReadOnly","ReadWrite"]}}

### fsType

`string` · optional (explicit presence)

fsType is Filesystem type to mount. Must be a filesystem type supported by
the host operating system. Ex. "ext4", "xfs", "ntfs". Implicitly inferred
to be "ext4" if unspecified.

Unset, the cluster writes "ext4".

### readOnly

`bool` · optional (explicit presence)

readOnly Defaults to false (read/write). ReadOnly here will force the
ReadOnly setting in VolumeMounts.

Unset, the cluster writes false.

### kind

`string` · optional (explicit presence)

kind expected values are Shared: multiple blob disks per storage account
Dedicated: single blob disk per storage account  Managed: azure managed
data disk (only in managed availability set). defaults to shared.

- rule: {"string":{"in":["Shared","Dedicated","Managed"]}}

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
