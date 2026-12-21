# KubernetesPerconaMongodbApiBalancerSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBalancerSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBalancerSpec turns the balancer, which moves
chunks between shards, on or off. Faithful to upstream BalancerSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `enabled` | `bool` |  |  |  |

## Field Details

### enabled

`bool` · optional (explicit presence)

Whether the balancer runs. On when unset.

## Used By

- KubernetesMongodb
