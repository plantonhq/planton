# KubernetesPerconaMongodbApiMongodSpecWiredTigerCollectionConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTigerCollectionConfig` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiMongodSpecWiredTigerCollectionConfig is
collection compression. Faithful to upstream
MongodSpecWiredTigerCollectionConfig.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `blockCompressor` | `string` |  |  |  |

## Field Details

### blockCompressor

`string` · optional (explicit presence)

`none`, `snappy`, `zlib` or `zstd`.

## Used By

- KubernetesMongodb
