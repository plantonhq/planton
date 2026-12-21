# KubernetesCoreV1ApiPhotonPersistentDiskVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPhotonPersistentDiskVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPhotonPersistentDiskVolumeSource: Represents a Photon
Controller persistent disk resource.

Faithful to upstream core/v1 PhotonPersistentDiskVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `pdID` | `string` | yes |  |  |
| `fsType` | `string` |  |  |  |

## Field Details

### pdID

`string` · required

pdID is the ID that identifies Photon Controller persistent disk.

- rule: {"string":{"minLen":"1"}}

### fsType

`string`

fsType is the filesystem type to mount. Must be a filesystem type supported
by the host operating system. Ex. "ext4", "xfs", "ntfs". Implicitly
inferred to be "ext4" if unspecified.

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
