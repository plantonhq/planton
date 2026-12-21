# DigitalOceanAppIngress

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppIngress` -- described once here; every kind that holds it links to this page.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `rules` | [`[]DigitalOceanAppIngressRule`](dev.planton.digitalocean.DigitalOceanAppIngressRule.md) |  |  |  |
| `secureHeader` | [`DigitalOceanAppSecureHeader`](dev.planton.digitalocean.DigitalOceanAppSecureHeader.md) |  |  |  |

## Field Details

### rules

[`[]DigitalOceanAppIngressRule`](dev.planton.digitalocean.DigitalOceanAppIngressRule.md)

Its fields are described once, on the [[]DigitalOceanAppIngressRule](dev.planton.digitalocean.DigitalOceanAppIngressRule.md) page.

### secureHeader

[`DigitalOceanAppSecureHeader`](dev.planton.digitalocean.DigitalOceanAppSecureHeader.md)

One response header added to every route of this ingress. The provider
schema caps this at one header. Both provisioners deploy it.

Its fields are described once, on the [DigitalOceanAppSecureHeader](dev.planton.digitalocean.DigitalOceanAppSecureHeader.md) page.

## Used By

- DigitalOceanApp
