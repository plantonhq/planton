# KubernetesPerconaMongodbApiMongodSpecInMemoryEngineConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecInMemoryEngineConfig` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiMongodSpecInMemoryEngineConfig sizes the
in-memory engine. Faithful to upstream MongodSpecInMemoryEngineConfig.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `inMemorySizeRatio` | `double` |  |  |  |

## Field Details

### inMemorySizeRatio

`double`

Its share of the container's memory limit (`0.9`).

## Used By

- KubernetesMongodb
