# KubernetesCoreV1ApiScaleIOVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiScaleIOVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiScaleIOVolumeSource represents a persistent ScaleIO
volume.

Faithful to upstream core/v1 ScaleIOVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `gateway` | `string` | yes |  |  |
| `system` | `string` | yes |  |  |
| `secretRef` | [`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) | yes |  |  |
| `sslEnabled` | `bool` |  |  |  |
| `protectionDomain` | `string` |  |  |  |
| `storagePool` | `string` |  |  |  |
| `storageMode` | `string` |  |  |  |
| `volumeName` | `string` |  |  |  |
| `fsType` | `string` |  |  |  |
| `readOnly` | `bool` |  |  |  |

## Field Details

### gateway

`string` · required

gateway is the host address of the ScaleIO API Gateway.

- rule: {"string":{"minLen":"1"}}

### system

`string` · required

system is the name of the storage system as configured in ScaleIO.

- rule: {"string":{"minLen":"1"}}

### secretRef

[`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) · required

secretRef references to the secret for ScaleIO user and other sensitive
information. If this is not provided, Login operation will fail.

Its fields are described once, on the [KubernetesCoreV1ApiLocalObjectReference](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) page.

- rule: {"required":true}

### sslEnabled

`bool`

sslEnabled Flag enable/disable SSL communication with Gateway, default
false.

### protectionDomain

`string`

protectionDomain is the name of the ScaleIO Protection Domain for the
configured storage.

### storagePool

`string`

storagePool is the ScaleIO Storage Pool associated with the protection
domain.

### storageMode

`string`

storageMode indicates whether the storage for a volume should be
ThickProvisioned or ThinProvisioned. Default is ThinProvisioned.

Unset, the cluster writes "ThinProvisioned".

### volumeName

`string`

volumeName is the name of a volume already created in the ScaleIO system
that is associated with this volume source.

### fsType

`string`

fsType is the filesystem type to mount. Must be a filesystem type supported
by the host operating system. Ex. "ext4", "xfs", "ntfs". Default is "xfs".

Unset, the cluster writes "xfs".

### readOnly

`bool`

readOnly Defaults to false (read/write). ReadOnly here will force the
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
