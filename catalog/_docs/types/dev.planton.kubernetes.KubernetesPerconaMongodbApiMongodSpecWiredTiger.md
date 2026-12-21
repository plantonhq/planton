# KubernetesPerconaMongodbApiMongodSpecWiredTiger

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTiger` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiMongodSpecWiredTiger is WiredTiger's settings.
Faithful to upstream MongodSpecWiredTiger.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `collectionConfig` | [`KubernetesPerconaMongodbApiMongodSpecWiredTigerCollectionConfig`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTigerCollectionConfig.md) |  |  |  |
| `engineConfig` | [`KubernetesPerconaMongodbApiMongodSpecWiredTigerEngineConfig`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTigerEngineConfig.md) |  |  |  |
| `indexConfig` | [`KubernetesPerconaMongodbApiMongodSpecWiredTigerIndexConfig`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTigerIndexConfig.md) |  |  |  |

## Field Details

### collectionConfig

[`KubernetesPerconaMongodbApiMongodSpecWiredTigerCollectionConfig`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTigerCollectionConfig.md)

Collection compression.

Its fields are described once, on the [KubernetesPerconaMongodbApiMongodSpecWiredTigerCollectionConfig](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTigerCollectionConfig.md) page.

### engineConfig

[`KubernetesPerconaMongodbApiMongodSpecWiredTigerEngineConfig`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTigerEngineConfig.md)

The cache and the journal.

Its fields are described once, on the [KubernetesPerconaMongodbApiMongodSpecWiredTigerEngineConfig](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTigerEngineConfig.md) page.

### indexConfig

[`KubernetesPerconaMongodbApiMongodSpecWiredTigerIndexConfig`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTigerIndexConfig.md)

Index compression.

Its fields are described once, on the [KubernetesPerconaMongodbApiMongodSpecWiredTigerIndexConfig](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTigerIndexConfig.md) page.

## Used By

- KubernetesMongodb
