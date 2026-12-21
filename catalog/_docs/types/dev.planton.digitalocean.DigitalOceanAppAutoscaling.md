# DigitalOceanAppAutoscaling

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppAutoscaling` -- described once here; every kind that holds it links to this page.

Horizontal autoscaling on CPU. Available on services and workers only.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `minInstanceCount` | `uint32` | yes |  |  |
| `maxInstanceCount` | `uint32` | yes |  |  |
| `cpuPercent` | `uint32` | yes | `80` |  |

## Field Details

### minInstanceCount

`uint32` · required

Smallest number of instances while autoscaling. At least 1.

- rule: {"required":true,"uint32":{"gte":1}}

### maxInstanceCount

`uint32` · required

Largest number of instances while autoscaling. At least 1, and greater
than min_instance_count.

- rule: {"required":true,"uint32":{"gte":1}}

### cpuPercent

`uint32` · required

Target average CPU percent (1-100) that autoscaling aims for. The
provider requires this leaf inside metrics.cpu.

- default: `80`
- rule: {"required":true,"uint32":{"lte":100,"gte":1}}

## Validation Rules

- `autoscale_min_lt_max`: min_instance_count must be less than max_instance_count

## Used By

- DigitalOceanApp
