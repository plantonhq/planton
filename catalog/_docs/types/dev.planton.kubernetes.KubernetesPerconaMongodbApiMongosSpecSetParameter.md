# KubernetesPerconaMongodbApiMongosSpecSetParameter

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosSpecSetParameter` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiMongosSpecSetParameter is mongos `setParameter`
values. Faithful to upstream MongosSpecSetParameter.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `cursorTimeoutMillis` | `int32` |  |  |  |

## Field Details

### cursorTimeoutMillis

`int32`

Milliseconds an idle cursor lives.

## Used By

- KubernetesMongodb
