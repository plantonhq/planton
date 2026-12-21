# DigitalOceanAppPapertrailLog

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppPapertrailLog` -- described once here; every kind that holds it links to this page.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `endpoint` | `string` | yes |  |  |

## Field Details

### endpoint

`string` · required

Syslog endpoint, for example logs.papertrailapp.com:12345

- rule: {"required":true}

## Used By

- DigitalOceanApp
- DigitalOceanFunction
