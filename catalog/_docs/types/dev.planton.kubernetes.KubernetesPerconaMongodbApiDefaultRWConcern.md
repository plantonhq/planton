# KubernetesPerconaMongodbApiDefaultRWConcern

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiDefaultRWConcern` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiDefaultRWConcern is the cluster-wide default
read and write concern. Faithful to upstream DefaultRWConcern.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `readConcern` | `string` |  |  |  |
| `writeConcern` | [`KubernetesPerconaMongodbApiDefaultWriteConcernSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiDefaultWriteConcernSpec.md) |  |  |  |

## Field Details

### readConcern

`string`

`local`, `available` or `majority`.

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["local","available","majority"]}}

### writeConcern

[`KubernetesPerconaMongodbApiDefaultWriteConcernSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiDefaultWriteConcernSpec.md)

The default write concern.

Its fields are described once, on the [KubernetesPerconaMongodbApiDefaultWriteConcernSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiDefaultWriteConcernSpec.md) page.

## Used By

- KubernetesMongodb
