# DigitalOceanAppLogDestination

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppLogDestination` -- described once here; every kind that holds it links to this page.

One log drain on a service, worker, job, or function. Set exactly one sink.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `papertrail` | [`DigitalOceanAppPapertrailLog`](dev.planton.digitalocean.DigitalOceanAppPapertrailLog.md) |  |  |  |
| `datadog` | [`DigitalOceanAppDatadogLog`](dev.planton.digitalocean.DigitalOceanAppDatadogLog.md) |  |  |  |
| `logtail` | [`DigitalOceanAppLogtailLog`](dev.planton.digitalocean.DigitalOceanAppLogtailLog.md) |  |  |  |
| `openSearch` | [`DigitalOceanAppOpenSearchLog`](dev.planton.digitalocean.DigitalOceanAppOpenSearchLog.md) |  |  |  |

## Field Details

### name

`string` · required

- rule: {"required":true,"string":{"minLen":"1"}}

### papertrail

[`DigitalOceanAppPapertrailLog`](dev.planton.digitalocean.DigitalOceanAppPapertrailLog.md)

Its fields are described once, on the [DigitalOceanAppPapertrailLog](dev.planton.digitalocean.DigitalOceanAppPapertrailLog.md) page.

### datadog

[`DigitalOceanAppDatadogLog`](dev.planton.digitalocean.DigitalOceanAppDatadogLog.md)

Its fields are described once, on the [DigitalOceanAppDatadogLog](dev.planton.digitalocean.DigitalOceanAppDatadogLog.md) page.

### logtail

[`DigitalOceanAppLogtailLog`](dev.planton.digitalocean.DigitalOceanAppLogtailLog.md)

Its fields are described once, on the [DigitalOceanAppLogtailLog](dev.planton.digitalocean.DigitalOceanAppLogtailLog.md) page.

### openSearch

[`DigitalOceanAppOpenSearchLog`](dev.planton.digitalocean.DigitalOceanAppOpenSearchLog.md)

Its fields are described once, on the [DigitalOceanAppOpenSearchLog](dev.planton.digitalocean.DigitalOceanAppOpenSearchLog.md) page.

## Validation Rules

- `log_destination_one_sink`: set exactly one sink: papertrail, datadog, logtail, or open_search

## Used By

- DigitalOceanApp
- DigitalOceanFunction
