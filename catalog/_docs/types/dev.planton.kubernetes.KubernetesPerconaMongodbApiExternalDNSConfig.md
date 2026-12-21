# KubernetesPerconaMongodbApiExternalDNSConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiExternalDNSConfig` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiExternalDNSConfig is the DNS records
external-dns creates for exposed Services. Faithful to upstream
ExternalDNSConfig.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `prefix` | `string` |  |  |  |
| `domain` | `string` | yes |  |  |
| `ttl` | `int32` |  |  |  |

## Field Details

### prefix

`string`

A prefix for the record names.

### domain

`string` · required

The domain the records go in.

- rule: {"string":{"minLen":"1"}}

### ttl

`int32`

The records' TTL, in seconds.

## Used By

- KubernetesMongodb
