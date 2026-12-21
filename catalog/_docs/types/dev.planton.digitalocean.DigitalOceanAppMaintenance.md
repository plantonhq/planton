# DigitalOceanAppMaintenance

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppMaintenance` -- described once here; every kind that holds it links to this page.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `enabled` | `bool` |  |  |  |
| `archive` | `bool` |  |  |  |
| `offlinePageUrl` | `string` |  |  |  |

## Field Details

### enabled

`bool`

### archive

`bool`

When true, the app is archived (and enabled is implied by the API).

### offlinePageUrl

`string`

## Used By

- DigitalOceanApp
