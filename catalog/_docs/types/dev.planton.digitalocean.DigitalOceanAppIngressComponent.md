# DigitalOceanAppIngressComponent

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppIngressComponent` -- described once here; every kind that holds it links to this page.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `preservePathPrefix` | `bool` |  |  |  |
| `rewrite` | `string` |  |  |  |

## Field Details

### name

`string` · required

Component name to send matching traffic to.

- rule: {"required":true}

### preservePathPrefix

`bool`

### rewrite

`string`

Rewrite the matched path before forwarding.

## Used By

- DigitalOceanApp
