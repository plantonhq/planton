# KubernetesCoreV1ApiPortworxVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPortworxVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPortworxVolumeSource represents a Portworx volume
resource.

Faithful to upstream core/v1 PortworxVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `volumeID` | `string` | yes |  |  |
| `fsType` | `string` |  |  |  |
| `readOnly` | `bool` |  |  |  |

## Field Details

### volumeID

`string` · required

volumeID uniquely identifies a Portworx volume.

- rule: {"string":{"minLen":"1"}}

### fsType

`string`

fSType represents the filesystem type to mount Must be a filesystem type
supported by the host operating system. Ex. "ext4", "xfs". Implicitly
inferred to be "ext4" if unspecified.

### readOnly

`bool`

readOnly defaults to false (read/write). ReadOnly here will force the
ReadOnly setting in VolumeMounts.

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
