# CertManagerAcmeHttp01GatewaySolver

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerAcmeHttp01GatewaySolver` -- described once here; every kind that holds it links to this page.

HTTP-01 challenge exposure via Gateway API. cert-manager creates ephemeral
HTTPRoutes attached to the given parent Gateways.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `parentRefs` | [`[]CertManagerGatewayParentRef`](dev.planton.kubernetes.CertManagerGatewayParentRef.md) | yes |  |  |
| `labels` | `map<string, string>` |  |  |  |
| `serviceType` | `string` |  |  |  |

## Field Details

### parentRefs

[`[]CertManagerGatewayParentRef`](dev.planton.kubernetes.CertManagerGatewayParentRef.md) · required

Gateways the challenge HTTPRoute attaches to. At least one required.

Its fields are described once, on the [[]CertManagerGatewayParentRef](dev.planton.kubernetes.CertManagerGatewayParentRef.md) page.

- rule: {"repeated":{"minItems":"1"}}

### labels

`map<string, string>`

Labels stamped on the ephemeral challenge HTTPRoute.

### serviceType

`string` · optional (explicit presence)

Service type for the challenge Service (NodePort default upstream).

- rule: service_type must be NodePort or ClusterIP

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
