# KubernetesPerconaMongodbApiMinioRetryer

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiMinioRetryer` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiMinioRetryer is how PBM retries failed MinIO
requests. Faithful to upstream MinioRetryer.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `numMaxRetries` | `int32` | yes |  |  |

## Field Details

### numMaxRetries

`int32` · required · optional (explicit presence)

The most retries for one request.

- rule: {"required":true}

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
