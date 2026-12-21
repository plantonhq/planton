# KubernetesPerconaMongodbApiShrinkOptsSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiShrinkOptsSpec` -- described once here; every kind that holds it links to this page.

ShrinkOptsSpec defines options for PVC shrink operations

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `maxDiskUsagePercent` | `int32` |  |  |  |

## Field Details

### maxDiskUsagePercent

`int32` · optional (explicit presence)

MaxDiskUsagePercent is the maximum allowed disk usage as a percentage
of the target PVC size. Shrink is rejected if any pod exceeds this
threshold. Default is 80 (20% headroom).

## Used By

- KubernetesMongodb
