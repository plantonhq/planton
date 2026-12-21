# DigitalOceanAppSlackWebhook

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppSlackWebhook` -- described once here; every kind that holds it links to this page.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `channel` | `string` | yes |  |  |
| `url` | `string` (sensitive) | yes |  |  |

## Field Details

### channel

`string` · required

- rule: {"required":true}

### url

`string` · required · sensitive

- rule: {"required":true}

## Used By

- DigitalOceanApp
- DigitalOceanFunction
