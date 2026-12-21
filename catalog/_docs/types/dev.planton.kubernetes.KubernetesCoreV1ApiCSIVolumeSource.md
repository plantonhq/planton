# KubernetesCoreV1ApiCSIVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiCSIVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiCSIVolumeSource: Represents a source location of a volume
to mount, managed by an external CSI driver.

Faithful to upstream core/v1 CSIVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `driver` | `string` | yes |  |  |
| `readOnly` | `bool` |  |  |  |
| `fsType` | `string` |  |  |  |
| `volumeAttributes` | `map<string, string>` |  |  |  |
| `nodePublishSecretRef` | [`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) |  |  |  |

## Field Details

### driver

`string` · required

driver is the name of the CSI driver that handles this volume. Consult with
your admin for the correct name as registered in the cluster.

- rule: {"string":{"minLen":"1"}}

### readOnly

`bool` · optional (explicit presence)

readOnly specifies a read-only configuration for the volume. Defaults to
false (read/write).

### fsType

`string` · optional (explicit presence)

fsType to mount. Ex. "ext4", "xfs", "ntfs". If not provided, the empty
value is passed to the associated CSI driver which will determine the
default filesystem to apply.

### volumeAttributes

`map<string, string>`

volumeAttributes stores driver-specific properties that are passed to the
CSI driver. Consult your driver's documentation for supported values.

### nodePublishSecretRef

[`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md)

nodePublishSecretRef is a reference to the secret object containing
sensitive information to pass to the CSI driver to complete the CSI
NodePublishVolume and NodeUnpublishVolume calls. This field is optional,
and  may be empty if no secret is required. If the secret object contains
more than one secret, all secret references are passed.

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
