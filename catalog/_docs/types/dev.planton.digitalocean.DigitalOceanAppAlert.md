# DigitalOceanAppAlert

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppAlert` -- described once here; every kind that holds it links to this page.

App-level alert (deployments, domains, autoscale events).

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `rule` | `enum` | yes |  |  |
| `disabled` | `bool` |  |  |  |
| `destinations` | [`DigitalOceanAppAlertDestinations`](dev.planton.digitalocean.DigitalOceanAppAlertDestinations.md) |  |  |  |

## Field Details

### rule

`enum` · required

- rule: {"required":true}

Allowed values (use exactly as shown):

- `digital_ocean_app_alert_rule_unspecified`
- `deployment_failed`
- `deployment_live`
- `deployment_started`
- `deployment_canceled`
- `domain_failed`
- `domain_live`
- `autoscale_failed`
- `autoscale_succeeded`

### disabled

`bool`

### destinations

[`DigitalOceanAppAlertDestinations`](dev.planton.digitalocean.DigitalOceanAppAlertDestinations.md)

Its fields are described once, on the [DigitalOceanAppAlertDestinations](dev.planton.digitalocean.DigitalOceanAppAlertDestinations.md) page.

## Used By

- DigitalOceanApp
