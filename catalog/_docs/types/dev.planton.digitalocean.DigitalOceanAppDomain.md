# DigitalOceanAppDomain

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppDomain` -- described once here; every kind that holds it links to this page.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `wildcard` | `bool` |  |  |  |
| `zone` | `string \| valueFrom` |  |  | DigitalOceanDnsZone (`status.outputs.zone_name`) |
| `type` | `string` |  |  |  |

## Field Details

### name

`string` · required

Hostname, for example www.example.com

- rule: {"required":true,"string":{"minLen":"1"}}

### wildcard

`bool`

### zone

`string | valueFrom`

DigitalOcean-managed DNS zone that should receive the records. Omit when
the domain is managed elsewhere and you will create records yourself.

- references: DigitalOceanDnsZone (`status.outputs.zone_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: DigitalOceanDnsZone, name: <that resource's name>, fieldPath: status.outputs.zone_name}}

### type

`string`

(Optional) The role of the domain, as the provider's own tokens.
When unset, App Platform treats the domain as DEFAULT.

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["DEFAULT","PRIMARY","ALIAS"]}}

## Used By

- DigitalOceanApp
