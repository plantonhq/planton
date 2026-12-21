# KubernetesPerconaMongodbApiSharding

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiSharding` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiSharding is a sharded topology: each
`spec.replsets` entry becomes a shard, the config servers hold the
cluster's metadata, and mongos routes queries. Faithful to upstream
Sharding.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `enabled` | `bool` | yes |  |  |
| `configsvrReplSet` | [`KubernetesPerconaMongodbApiReplsetSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiReplsetSpec.md) |  |  |  |
| `mongos` | [`KubernetesPerconaMongodbApiMongosSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosSpec.md) |  |  |  |
| `balancer` | [`KubernetesPerconaMongodbApiBalancerSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBalancerSpec.md) |  |  |  |

## Field Details

### enabled

`bool` · required · optional (explicit presence)

Makes the cluster sharded: each `spec.replsets` entry becomes a shard.

- rule: {"required":true}

### configsvrReplSet

[`KubernetesPerconaMongodbApiReplsetSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiReplsetSpec.md)

The config server replica set. Required when sharding is enabled; 3
members is the production size.

Its fields are described once, on the [KubernetesPerconaMongodbApiReplsetSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiReplsetSpec.md) page.

### mongos

[`KubernetesPerconaMongodbApiMongosSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosSpec.md)

The mongos routers. Required when sharding is enabled.

Its fields are described once, on the [KubernetesPerconaMongodbApiMongosSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosSpec.md) page.

### balancer

[`KubernetesPerconaMongodbApiBalancerSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBalancerSpec.md)

The sharded cluster's balancer.

Its fields are described once, on the [KubernetesPerconaMongodbApiBalancerSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiBalancerSpec.md) page.

## Used By

- KubernetesMongodb
