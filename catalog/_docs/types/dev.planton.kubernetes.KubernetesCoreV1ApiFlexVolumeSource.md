# KubernetesCoreV1ApiFlexVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiFlexVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiFlexVolumeSource: FlexVolume represents a generic volume
resource that is provisioned/attached using an exec based plugin.

Faithful to upstream core/v1 FlexVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `driver` | `string` | yes |  |  |
| `fsType` | `string` |  |  |  |
| `secretRef` | [`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) |  |  |  |
| `readOnly` | `bool` |  |  |  |
| `options` | `map<string, string>` |  |  |  |

## Field Details

### driver

`string` · required

driver is the name of the driver to use for this volume.

- rule: {"string":{"minLen":"1"}}

### fsType

`string`

fsType is the filesystem type to mount. Must be a filesystem type supported
by the host operating system. Ex. "ext4", "xfs", "ntfs". The default
filesystem depends on FlexVolume script.

### secretRef

[`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md)

secretRef is Optional: secretRef is reference to the secret object
containing sensitive information to pass to the plugin scripts. This may be
empty if no secret object is specified. If the secret object contains more
than one secret, all secrets are passed to the plugin scripts.

Its fields are described once, on the [KubernetesCoreV1ApiLocalObjectReference](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) page.

### readOnly

`bool`

readOnly is Optional: defaults to false (read/write). ReadOnly here will
force the ReadOnly setting in VolumeMounts.

### options

`map<string, string>`

options is Optional: this field holds extra command options if any.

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
