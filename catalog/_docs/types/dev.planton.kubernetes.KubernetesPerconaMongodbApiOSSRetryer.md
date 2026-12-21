# KubernetesPerconaMongodbApiOSSRetryer

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiOSSRetryer` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiOSSRetryer is how PBM retries failed OSS
requests. Faithful to upstream OSSRetryer.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `maxAttempts` | `int32` | yes |  |  |
| `maxBackoff` | `string` | yes |  |  |
| `baseDelay` | `string` | yes |  |  |

## Field Details

### maxAttempts

`int32` · required · optional (explicit presence)

The most attempts for one request.

- rule: {"required":true}

### maxBackoff

`string` · required

The longest wait between attempts, as a Go duration.

- rule: {"string":{"minLen":"1"}}

### baseDelay

`string` · required

The first wait, as a Go duration.

- rule: {"string":{"minLen":"1"}}

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
