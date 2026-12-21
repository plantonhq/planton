# KubernetesPerconaMongodbApiAutoscalingSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiAutoscalingSpec` -- described once here; every kind that holds it links to this page.

AutoscalingSpec defines the configuration for automatic storage expansion

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `enabled` | `bool` |  |  |  |
| `triggerThresholdPercent` | `int32` |  |  |  |
| `growthStep` | `string` |  |  |  |
| `maxSize` | `string` |  |  |  |

## Field Details

### enabled

`bool`

Enabled enables storage autoscaling for all replica sets

### triggerThresholdPercent

`int32`

TriggerThresholdPercent is the percentage of disk usage that triggers
automatic storage expansion

### growthStep

`string`

GrowthStep is the amount to add to storage when the threshold is exceeded
(e.g., "2Gi")

### maxSize

`string`

MaxSize is the maximum size for PVCs (e.g., "100Gi")
If set, autoscaling will not increase storage beyond this limit

## Used By

- KubernetesMongodb
