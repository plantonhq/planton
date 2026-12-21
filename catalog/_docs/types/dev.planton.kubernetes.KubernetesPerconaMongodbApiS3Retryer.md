# KubernetesPerconaMongodbApiS3Retryer

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiS3Retryer` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiS3Retryer is how PBM retries failed S3 requests.
Faithful to upstream S3Retryer.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `numMaxRetries` | `int32` |  |  |  |
| `minRetryDelay` | `string` |  |  |  |
| `maxRetryDelay` | `string` |  |  |  |

## Field Details

### numMaxRetries

`int32`

The most retries for one request.

### minRetryDelay

`string`

The shortest wait between retries, as a Go duration (`30ms`).

### maxRetryDelay

`string`

The longest wait between retries, as a Go duration (`5m`).

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
