# KubernetesPerconaMongodbApiDefaultWriteConcernSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiDefaultWriteConcernSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiDefaultWriteConcernSpec is the default write
concern. Faithful to upstream DefaultWriteConcernSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `w` | `string` |  |  |  |
| `wtimeout` | `int32` |  |  |  |

## Field Details

### w

`string`

How many members acknowledge a write: a number, or `majority`.

### wtimeout

`int32`

Milliseconds a write waits for acknowledgment.

## Used By

- KubernetesMongodb
