# DigitalOceanAppTermination

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppTermination` -- described once here; every kind that holds it links to this page.

Shutdown behavior. drain_seconds is valid on services only (HTTP connection
draining); workers and jobs accept only grace_period_seconds.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `gracePeriodSeconds` | `uint32` |  |  |  |
| `drainSeconds` | `uint32` |  |  |  |

## Field Details

### gracePeriodSeconds

`uint32` · optional (explicit presence)

Seconds to wait for in-flight work after SIGTERM. Range 1-600. Server
default is 120 when omitted.

- rule: {"uint32":{"lte":600,"gte":1}}

### drainSeconds

`uint32` · optional (explicit presence)

Seconds to drain HTTP connections on a service before SIGTERM. Range
1-110. Server default is 15. Ignored (and rejected by CEL on workers/jobs)
unless the component is a service.

- rule: {"uint32":{"lte":110,"gte":1}}

## Used By

- DigitalOceanApp
