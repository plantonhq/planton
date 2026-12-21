# KubernetesCoreV1ApiModifyVolumeStatus

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiModifyVolumeStatus` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiModifyVolumeStatus represents the status object of
ControllerModifyVolume operation.

Faithful to upstream core/v1 ModifyVolumeStatus.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `targetVolumeAttributesClassName` | `string` |  |  |  |
| `status` | `string` | yes |  |  |

## Field Details

### targetVolumeAttributesClassName

`string`

targetVolumeAttributesClassName is the name of the VolumeAttributesClass
the PVC currently being reconciled.

### status

`string` · required

status is the status of the ControllerModifyVolume operation: Pending (the
claim cannot be modified due to unmet requirements, such as the specified
VolumeAttributesClass not existing), InProgress (the volume is being
modified) or Infeasible (the request was rejected as invalid by the CSI
driver; to resolve it, specify a valid VolumeAttributesClass).

- rule: {"string":{"minLen":"1"}}

## Used By

- KubernetesMongodb
