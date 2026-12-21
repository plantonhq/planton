# KubernetesPerconaMongodbApiStorageScalingSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiStorageScalingSpec` -- described once here; every kind that holds it links to this page.

StorageScalingSpec defines the configuration for storage scaling behavior

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `enableExternalAutoscaling` | `bool` |  |  |  |
| `enableVolumeScaling` | `bool` |  |  |  |
| `enableVolumeShrink` | `bool` |  |  |  |
| `shrinkOpts` | [`KubernetesPerconaMongodbApiShrinkOptsSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiShrinkOptsSpec.md) |  |  |  |
| `autoscaling` | [`KubernetesPerconaMongodbApiAutoscalingSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiAutoscalingSpec.md) |  |  |  |

## Field Details

### enableExternalAutoscaling

`bool`

EnableExternalAutoscaling delegates volume autoscaling to an external
system (e.g., Kubernetes VPA)
When enabled, the operator skips internal autoscaling and resize
operations

### enableVolumeScaling

`bool`

EnableVolumeScaling allows volume expansion operations
When disabled, PVC sizes will not be scaled up even if storage changes in
the spec

### enableVolumeShrink

`bool`

EnableVolumeShrink allows PVC shrink operations by deleting and
recreating PVCs. It requires an initial sync for data recovery; only
enable it when the replica set is healthy.

### shrinkOpts

[`KubernetesPerconaMongodbApiShrinkOptsSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiShrinkOptsSpec.md)

ShrinkOpts configures PVC shrink behavior

Its fields are described once, on the [KubernetesPerconaMongodbApiShrinkOptsSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiShrinkOptsSpec.md) page.

### autoscaling

[`KubernetesPerconaMongodbApiAutoscalingSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiAutoscalingSpec.md)

Autoscaling configures automatic storage expansion based on disk usage

Its fields are described once, on the [KubernetesPerconaMongodbApiAutoscalingSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiAutoscalingSpec.md) page.

## Validation Rules

- `storage_scaling.autoscaling_needs_volume_scaling`: Storage autoscaling grows volumes, so it needs enableVolumeScaling.
- `storage_scaling.autoscaling_or_external`: Choose one autoscaler: the operator's (autoscaling) or an external one (enableExternalAutoscaling).

## Used By

- KubernetesMongodb
