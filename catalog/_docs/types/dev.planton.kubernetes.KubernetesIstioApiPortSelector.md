# KubernetesIstioApiPortSelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesIstioApiPortSelector` -- described once here; every kind that holds it links to this page.

KubernetesIstioApiPortSelector selects a policy's applicability to a specific port.
Faithful to istio.io/api `istio.type.v1beta1.PortSelector`.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `number` | `uint32` |  |  |  |

## Field Details

### number

`uint32`

Port number (1-65535).

- rule: {"uint32":{"lte":65535,"gte":1}}

## Used By

- KubernetesDestinationRule
