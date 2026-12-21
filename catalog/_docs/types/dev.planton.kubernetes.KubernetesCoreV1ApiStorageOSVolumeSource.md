# KubernetesCoreV1ApiStorageOSVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiStorageOSVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiStorageOSVolumeSource: Represents a StorageOS persistent
volume resource.

Faithful to upstream core/v1 StorageOSVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `volumeName` | `string` |  |  |  |
| `volumeNamespace` | `string` |  |  |  |
| `fsType` | `string` |  |  |  |
| `readOnly` | `bool` |  |  |  |
| `secretRef` | [`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) |  |  |  |

## Field Details

### volumeName

`string`

volumeName is the human-readable name of the StorageOS volume.  Volume
names are only unique within a namespace.

### volumeNamespace

`string`

volumeNamespace specifies the scope of the volume within StorageOS.  If no
namespace is specified then the Pod's namespace will be used.  This allows
the Kubernetes name scoping to be mirrored within StorageOS for tighter
integration. Set VolumeName to any name to override the default behaviour.
Set to "default" if you are not using namespaces within StorageOS.
Namespaces that do not pre-exist within StorageOS will be created.

### fsType

`string`

fsType is the filesystem type to mount. Must be a filesystem type supported
by the host operating system. Ex. "ext4", "xfs", "ntfs". Implicitly
inferred to be "ext4" if unspecified.

### readOnly

`bool`

readOnly defaults to false (read/write). ReadOnly here will force the
ReadOnly setting in VolumeMounts.

### secretRef

[`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md)

secretRef specifies the secret to use for obtaining the StorageOS API
credentials.  If not specified, default values will be attempted.

Its fields are described once, on the [KubernetesCoreV1ApiLocalObjectReference](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) page.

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
