# KubernetesCoreV1ApiPersistentVolumeClaimStatus

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimStatus` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPersistentVolumeClaimStatus is the current status of a
persistent volume claim.

Faithful to upstream core/v1 PersistentVolumeClaimStatus.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `phase` | `string` |  |  |  |
| `accessModes` | `[]string` |  |  |  |
| `capacity` | `map<string, string>` |  |  |  |
| `conditions` | [`[]KubernetesCoreV1ApiPersistentVolumeClaimCondition`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimCondition.md) |  |  |  |
| `allocatedResources` | `map<string, string>` |  |  |  |
| `allocatedResourceStatuses` | `map<string, string>` |  |  |  |
| `currentVolumeAttributesClassName` | `string` |  |  |  |
| `modifyVolumeStatus` | [`KubernetesCoreV1ApiModifyVolumeStatus`](dev.planton.kubernetes.KubernetesCoreV1ApiModifyVolumeStatus.md) |  |  |  |
| `healthStatus` | [`KubernetesCoreV1ApiVolumeHealthStatus`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeHealthStatus.md) |  |  |  |

## Field Details

### phase

`string`

phase represents the current phase of PersistentVolumeClaim.

### accessModes

`[]string`

accessModes contains the actual access modes the volume backing the PVC
has. More info:
https://kubernetes.io/docs/concepts/storage/persistent-volumes#access-modes-1

### capacity

`map<string, string>`

capacity represents the actual resources of the underlying volume.

### conditions

[`[]KubernetesCoreV1ApiPersistentVolumeClaimCondition`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimCondition.md)

conditions is the current Condition of persistent volume claim. If
underlying persistent volume is being resized then the Condition will be
set to 'Resizing'.

Its fields are described once, on the [[]KubernetesCoreV1ApiPersistentVolumeClaimCondition](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimCondition.md) page.

### allocatedResources

`map<string, string>`

allocatedResources tracks the resources allocated to a PVC including its
capacity. Key names follow standard Kubernetes label syntax: `storage` for
the capacity of the volume, or an implementation-defined prefixed name for
a custom resource.

### allocatedResourceStatuses

`map<string, string>`

allocatedResourceStatuses stores status of resource being resized for the
given PVC, keyed like allocatedResources (`storage`, or a prefixed custom
resource name).

### currentVolumeAttributesClassName

`string` · optional (explicit presence)

currentVolumeAttributesClassName is the current name of the
VolumeAttributesClass the PVC is using. When unset, there is no
VolumeAttributeClass applied to this PersistentVolumeClaim.

### modifyVolumeStatus

[`KubernetesCoreV1ApiModifyVolumeStatus`](dev.planton.kubernetes.KubernetesCoreV1ApiModifyVolumeStatus.md)

ModifyVolumeStatus represents the status object of ControllerModifyVolume
operation. When this is unset, there is no ModifyVolume operation being
attempted.

Its fields are described once, on the [KubernetesCoreV1ApiModifyVolumeStatus](dev.planton.kubernetes.KubernetesCoreV1ApiModifyVolumeStatus.md) page.

### healthStatus

[`KubernetesCoreV1ApiVolumeHealthStatus`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeHealthStatus.md)

healthStatus contains the latest controller-reported health information
for the volume bound to this claim.

Its fields are described once, on the [KubernetesCoreV1ApiVolumeHealthStatus](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeHealthStatus.md) page.

## Used By

- KubernetesMongodb
