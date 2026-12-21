# KubernetesCoreV1ApiPersistentVolumeClaimCondition

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimCondition` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPersistentVolumeClaimCondition contains details about
state of pvc.

Faithful to upstream core/v1 PersistentVolumeClaimCondition.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `type` | `string` | yes |  |  |
| `status` | `string` | yes |  |  |
| `lastProbeTime` | `string` |  |  |  |
| `lastTransitionTime` | `string` |  |  |  |
| `reason` | `string` |  |  |  |
| `message` | `string` |  |  |  |

## Field Details

### type

`string` · required

Type is the type of the condition.

- rule: {"string":{"minLen":"1"}}

### status

`string` · required

Status is the status of the condition. Can be True, False, Unknown.

- rule: {"string":{"minLen":"1"}}

### lastProbeTime

`string`

lastProbeTime is the time we probed the condition (RFC 3339).

### lastTransitionTime

`string`

lastTransitionTime is the time the condition transitioned from one status
to another (RFC 3339).

### reason

`string`

reason is a unique, this should be a short, machine understandable string
that gives the reason for condition's last transition. If it reports
"Resizing" that means the underlying persistent volume is being resized.

### message

`string`

message is the human-readable message indicating details about last
transition.

## Used By

- KubernetesMongodb
