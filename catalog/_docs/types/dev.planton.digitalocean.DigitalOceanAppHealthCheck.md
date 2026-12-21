# DigitalOceanAppHealthCheck

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppHealthCheck` -- described once here; every kind that holds it links to this page.

HTTP/TCP health check. The same shape is used for readiness (health_check)
and liveness (liveness_health_check) on services; workers only have the
liveness variant. Both provisioners deploy both variants.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `port` | `uint32` |  |  |  |
| `httpPath` | `string` |  |  |  |
| `initialDelaySeconds` | `uint32` |  |  |  |
| `periodSeconds` | `uint32` |  |  |  |
| `timeoutSeconds` | `uint32` |  |  |  |
| `successThreshold` | `uint32` |  |  |  |
| `failureThreshold` | `uint32` |  |  |  |

## Field Details

### port

`uint32` · optional (explicit presence)

Port to probe. Range 1-65535. When omitted, App Platform uses the
component's HTTP port.

- rule: {"uint32":{"lte":65535,"gte":1}}

### httpPath

`string`

HTTP path, for example /healthz. When omitted the probe is TCP.

### initialDelaySeconds

`uint32` · optional (explicit presence)

### periodSeconds

`uint32` · optional (explicit presence)

### timeoutSeconds

`uint32` · optional (explicit presence)

### successThreshold

`uint32` · optional (explicit presence)

### failureThreshold

`uint32` · optional (explicit presence)

## Used By

- DigitalOceanApp
