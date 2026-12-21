# DigitalOceanAppIngressMatch

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppIngressMatch` -- described once here; every kind that holds it links to this page.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `pathPrefix` | `string` |  |  |  |
| `authorityExact` | `string` |  |  |  |

## Field Details

### pathPrefix

`string`

Path prefix, for example /api

### authorityExact

`string`

Exact Host header to match. Both provisioners deploy it.

## Used By

- DigitalOceanApp
