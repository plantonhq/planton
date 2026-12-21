# DigitalOceanAppOpenSearchLog

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppOpenSearchLog` -- described once here; every kind that holds it links to this page.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `endpoint` | `string` |  |  |  |
| `indexName` | `string` |  |  |  |
| `clusterName` | `string` |  |  |  |
| `basicAuth` | [`DigitalOceanAppOpenSearchBasicAuth`](dev.planton.digitalocean.DigitalOceanAppOpenSearchBasicAuth.md) |  |  |  |

## Field Details

### endpoint

`string`

### indexName

`string`

### clusterName

`string`

### basicAuth

[`DigitalOceanAppOpenSearchBasicAuth`](dev.planton.digitalocean.DigitalOceanAppOpenSearchBasicAuth.md)

The provider requires this block even when user and password are empty
(App Platform's OpenSearch integration uses it as a placeholder).

Its fields are described once, on the [DigitalOceanAppOpenSearchBasicAuth](dev.planton.digitalocean.DigitalOceanAppOpenSearchBasicAuth.md) page.

## Used By

- DigitalOceanApp
- DigitalOceanFunction
