# KubernetesGatewayApiRouteNamespaces

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesGatewayApiRouteNamespaces` -- described once here; every kind that holds it links to this page.

KubernetesGatewayApiRouteNamespaces indicates the namespaces Routes are
selected from.

Upstream: RouteNamespaces in apis/v1/gateway_types.go

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `from` | `string` |  |  |  |
| `selector` | [`KubernetesGatewayApiLabelSelector`](dev.planton.kubernetes.KubernetesGatewayApiLabelSelector.md) |  |  |  |

## Field Details

### from

`string` · optional (explicit presence)

Where Routes are selected from: "All" (any namespace), "Selector"
(namespaces matching the selector), or "Same" (the Gateway's namespace).

Upstream default: "Same". Closed enum: All | Selector | Same.

- rule: from must be one of 'All', 'Selector', or 'Same'

### selector

[`KubernetesGatewayApiLabelSelector`](dev.planton.kubernetes.KubernetesGatewayApiLabelSelector.md)

Namespace label selector. Required (and only honored) when `from` is
"Selector".

Its fields are described once, on the [KubernetesGatewayApiLabelSelector](dev.planton.kubernetes.KubernetesGatewayApiLabelSelector.md) page.

## Used By

- KubernetesGateway
- KubernetesListenerSet
