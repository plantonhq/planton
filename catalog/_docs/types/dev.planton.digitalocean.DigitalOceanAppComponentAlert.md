# DigitalOceanAppComponentAlert

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppComponentAlert` -- described once here; every kind that holds it links to this page.

Component-level alert (CPU, memory, restart count). Function-specific
FUNCTIONS_* rules exist on the API but the Terraform provider rejects them
at this pin - do not set them.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `rule` | `enum` | yes |  |  |
| `operator` | `enum` | yes |  |  |
| `window` | `enum` | yes |  |  |
| `value` | `double` |  |  |  |
| `disabled` | `bool` |  |  |  |
| `destinations` | [`DigitalOceanAppAlertDestinations`](dev.planton.digitalocean.DigitalOceanAppAlertDestinations.md) |  |  |  |

## Field Details

### rule

`enum` · required

- rule: {"required":true}

Allowed values (use exactly as shown):

- `digital_ocean_app_component_alert_rule_unspecified`
- `cpu_utilization`
- `mem_utilization`
- `restart_count`

### operator

`enum` · required

- rule: {"required":true}

Allowed values (use exactly as shown):

- `digital_ocean_app_alert_operator_unspecified`
- `greater_than`
- `less_than`

### window

`enum` · required

- rule: {"required":true}

Allowed values (use exactly as shown):

- `digital_ocean_app_alert_window_unspecified`
- `five_minutes`
- `ten_minutes`
- `thirty_minutes`
- `one_hour`

### value

`double`

Threshold. For cpu_utilization / mem_utilization this is a percent; for
restart_count it is a count.

- rule: {"double":{"gte":0}}

### disabled

`bool`

### destinations

[`DigitalOceanAppAlertDestinations`](dev.planton.digitalocean.DigitalOceanAppAlertDestinations.md)

Its fields are described once, on the [DigitalOceanAppAlertDestinations](dev.planton.digitalocean.DigitalOceanAppAlertDestinations.md) page.

## Used By

- DigitalOceanApp
- DigitalOceanFunction
