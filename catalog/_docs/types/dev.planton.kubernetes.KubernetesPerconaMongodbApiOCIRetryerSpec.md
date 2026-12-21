# KubernetesPerconaMongodbApiOCIRetryerSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiOCIRetryerSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiOCIRetryerSpec is how PBM retries failed OCI
requests. Faithful to upstream OCIRetryerSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `maxAttempts` | `int32` | yes |  |  |
| `maxBackoff` | `int64` | yes |  |  |

## Field Details

### maxAttempts

`int32` · required · optional (explicit presence)

Total attempts including the first; 0 uses PBM's default and 1 disables
retries.

- rule: {"required":true}

### maxBackoff

`int64` · required · optional (explicit presence)

The longest wait between attempts, in nanoseconds; 0 uses PBM's default.

- rule: {"required":true}

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
