# KubernetesCoreV1ApiVolumeHealthCondition

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiVolumeHealthCondition` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiVolumeHealthCondition represents an adverse health
condition reported for a volume.

Faithful to upstream core/v1 VolumeHealthCondition.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `status` | `string` | yes |  |  |
| `reason` | `string` | yes |  |  |
| `message` | `string` |  |  |  |

## Field Details

### status

`string` · required

status is the machine-parseable health category: "Inaccessible" (the
volume cannot be accessed), "DataLoss" (data loss has been detected on the
volume) or "Degraded" (the volume is functioning with reduced capability).

- rule: {"string":{"minLen":"1"}}

### reason

`string` · required

reason is a brief CamelCase machine-parseable reason. Together with status
it forms the unique identity of a condition entry. Maximum permitted length
of a reason is 256 bytes.

- rule: {"string":{"minLen":"1"}}

### message

`string`

message is a human-readable description. Maximum permitted length of a
message is 1024 bytes.

## Used By

- KubernetesMongodb
