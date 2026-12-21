# KubernetesPerconaMongodbApiGCSRetryer

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiGCSRetryer` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiGCSRetryer is how PBM backs off between failed
Google Cloud Storage requests. Faithful to upstream GCSRetryer.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `backoffInitial` | `int64` | yes |  |  |
| `backoffMax` | `int64` | yes |  |  |
| `backoffMultiplier` | `double` | yes |  |  |

## Field Details

### backoffInitial

`int64` · required · optional (explicit presence)

The first wait, in nanoseconds.

- rule: {"required":true}

### backoffMax

`int64` · required · optional (explicit presence)

The longest wait, in nanoseconds.

- rule: {"required":true}

### backoffMultiplier

`double` · required · optional (explicit presence)

How much each wait grows over the last.

- rule: {"required":true}

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
