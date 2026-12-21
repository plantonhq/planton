# KubernetesGatewayApiRouteGroupKind

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesGatewayApiRouteGroupKind` -- described once here; every kind that holds it links to this page.

KubernetesGatewayApiRouteGroupKind identifies a Route group and kind allowed
on a listener.

Upstream: RouteGroupKind in apis/v1/gateway_types.go

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `group` | `string` |  |  |  |
| `kind` | `string` | yes |  |  |

## Field Details

### group

`string` · optional (explicit presence)

API group of the Route. Empty string selects the core API group.

Upstream default: "gateway.networking.k8s.io".
Group pattern: empty or an RFC 1123 subdomain (max 253).

- rule: {"string":{"maxLen":"253","pattern":"^$|^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$"}}

### kind

`string` · required

Kind of the Route (for example "HTTPRoute", "GRPCRoute", "TLSRoute").

Kind pattern: 1-63 chars, ^[a-zA-Z]([-a-zA-Z0-9]*[a-zA-Z0-9])?$

- rule: {"required":true,"string":{"minLen":"1","maxLen":"63","pattern":"^[a-zA-Z]([-a-zA-Z0-9]*[a-zA-Z0-9])?$"}}

## Used By

- KubernetesGateway
- KubernetesListenerSet
