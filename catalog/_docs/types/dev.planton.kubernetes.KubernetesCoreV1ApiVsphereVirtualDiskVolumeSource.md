# KubernetesCoreV1ApiVsphereVirtualDiskVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiVsphereVirtualDiskVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiVsphereVirtualDiskVolumeSource: Represents a vSphere
volume resource.

Faithful to upstream core/v1 VsphereVirtualDiskVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `volumePath` | `string` | yes |  |  |
| `fsType` | `string` |  |  |  |
| `storagePolicyName` | `string` |  |  |  |
| `storagePolicyID` | `string` |  |  |  |

## Field Details

### volumePath

`string` · required

volumePath is the path that identifies vSphere volume vmdk.

- rule: {"string":{"minLen":"1"}}

### fsType

`string`

fsType is filesystem type to mount. Must be a filesystem type supported by
the host operating system. Ex. "ext4", "xfs", "ntfs". Implicitly inferred
to be "ext4" if unspecified.

### storagePolicyName

`string`

storagePolicyName is the storage Policy Based Management (SPBM) profile
name.

### storagePolicyID

`string`

storagePolicyID is the storage Policy Based Management (SPBM) profile ID
associated with the StoragePolicyName.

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
