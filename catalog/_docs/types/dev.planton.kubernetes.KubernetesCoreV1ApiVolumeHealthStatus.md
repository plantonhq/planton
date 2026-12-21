# KubernetesCoreV1ApiVolumeHealthStatus

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiVolumeHealthStatus` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiVolumeHealthStatus contains health information for a
volume reported by the CSI controller plugin.

Faithful to upstream core/v1 VolumeHealthStatus.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `healthConditions` | [`[]KubernetesCoreV1ApiVolumeHealthCondition`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeHealthCondition.md) |  |  |  |
| `lastTransitionTime` | `string` |  |  |  |

## Field Details

### healthConditions

[`[]KubernetesCoreV1ApiVolumeHealthCondition`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeHealthCondition.md)

conditions is the set of adverse conditions reported by the CSI controller
plugin. An empty list means no adverse condition. At most 16 conditions
may be reported.

Its fields are described once, on the [[]KubernetesCoreV1ApiVolumeHealthCondition](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeHealthCondition.md) page.

### lastTransitionTime

`string`

lastTransitionTime is when the current set of conditions first appeared
(RFC 3339).

## Used By

- KubernetesMongodb
