# KubernetesPerconaMongodbApiMongodSpecWiredTigerEngineConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTigerEngineConfig` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiMongodSpecWiredTigerEngineConfig is WiredTiger's
cache and journal. Faithful to upstream MongodSpecWiredTigerEngineConfig.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `cacheSizeRatio` | `double` |  |  |  |
| `directoryForIndexes` | `bool` |  |  |  |
| `journalCompressor` | `string` |  |  |  |

## Field Details

### cacheSizeRatio

`double`

The cache's share of the container's memory limit (`0.5`).

### directoryForIndexes

`bool`

Stores indexes in their own directory.

### journalCompressor

`string` · optional (explicit presence)

The journal's compression: `none`, `snappy`, `zlib` or `zstd`.

## Used By

- KubernetesMongodb
