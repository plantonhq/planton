# DigitalOceanAppDatadogLog

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppDatadogLog` -- described once here; every kind that holds it links to this page.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `apiKey` | `string` (sensitive) | yes |  |  |
| `endpoint` | `string` |  |  |  |

## Field Details

### apiKey

`string` · required · sensitive

- rule: {"required":true}

### endpoint

`string`

Defaults to https://http-intake.logs.datadoghq.com when omitted.

## Used By

- DigitalOceanApp
- DigitalOceanFunction
