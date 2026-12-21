# DigitalOceanAppCorsAllowOrigins

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppCorsAllowOrigins` -- described once here; every kind that holds it links to this page.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `exact` | `string` |  |  |  |
| `regex` | `string` |  |  |  |

## Field Details

### exact

`string`

### regex

`string`

regex is an RE2 pattern. prefix-based matching is deprecated in the
provider and is not modeled.

## Used By

- DigitalOceanApp
