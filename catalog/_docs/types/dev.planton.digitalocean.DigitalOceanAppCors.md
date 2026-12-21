# DigitalOceanAppCors

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppCors` -- described once here; every kind that holds it links to this page.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `allowOrigins` | [`DigitalOceanAppCorsAllowOrigins`](dev.planton.digitalocean.DigitalOceanAppCorsAllowOrigins.md) |  |  |  |
| `allowMethods` | `[]string` |  |  |  |
| `allowHeaders` | `[]string` |  |  |  |
| `exposeHeaders` | `[]string` |  |  |  |
| `maxAge` | `string` |  |  |  |
| `allowCredentials` | `bool` |  |  |  |

## Field Details

### allowOrigins

[`DigitalOceanAppCorsAllowOrigins`](dev.planton.digitalocean.DigitalOceanAppCorsAllowOrigins.md)

Its fields are described once, on the [DigitalOceanAppCorsAllowOrigins](dev.planton.digitalocean.DigitalOceanAppCorsAllowOrigins.md) page.

### allowMethods

`[]string`

### allowHeaders

`[]string`

### exposeHeaders

`[]string`

### maxAge

`string`

Duration string, for example 5h30m

### allowCredentials

`bool`

## Used By

- DigitalOceanApp
