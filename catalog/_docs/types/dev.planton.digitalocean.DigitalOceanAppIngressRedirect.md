# DigitalOceanAppIngressRedirect

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppIngressRedirect` -- described once here; every kind that holds it links to this page.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `uri` | `string` |  |  |  |
| `authority` | `string` |  |  |  |
| `port` | `uint32` |  |  |  |
| `scheme` | `string` |  |  |  |
| `redirectCode` | `uint32` |  | `302` |  |

## Field Details

### uri

`string`

### authority

`string`

### port

`uint32` · optional (explicit presence)

### scheme

`string`

### redirectCode

`uint32` · optional (explicit presence)

HTTP status. Provider default is 302.

- default: `302`

## Used By

- DigitalOceanApp
