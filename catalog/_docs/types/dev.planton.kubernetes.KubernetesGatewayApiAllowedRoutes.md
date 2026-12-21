# KubernetesGatewayApiAllowedRoutes

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesGatewayApiAllowedRoutes` -- described once here; every kind that holds it links to this page.

KubernetesGatewayApiAllowedRoutes defines which Routes may attach to a
listener. Shared by KubernetesGateway listeners and KubernetesListenerSet
listener entries (one upstream AllowedRoutes type serves both).

Upstream: AllowedRoutes in apis/v1/gateway_types.go

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `namespaces` | [`KubernetesGatewayApiRouteNamespaces`](dev.planton.kubernetes.KubernetesGatewayApiRouteNamespaces.md) |  |  |  |
| `kinds` | [`[]KubernetesGatewayApiRouteGroupKind`](dev.planton.kubernetes.KubernetesGatewayApiRouteGroupKind.md) |  |  |  |

## Field Details

### namespaces

[`KubernetesGatewayApiRouteNamespaces`](dev.planton.kubernetes.KubernetesGatewayApiRouteNamespaces.md)

Namespaces from which Routes may attach. Defaults to the Gateway's own
namespace.

Its fields are described once, on the [KubernetesGatewayApiRouteNamespaces](dev.planton.kubernetes.KubernetesGatewayApiRouteNamespaces.md) page.

### kinds

[`[]KubernetesGatewayApiRouteGroupKind`](dev.planton.kubernetes.KubernetesGatewayApiRouteGroupKind.md)

Route kinds allowed to bind to this listener. When empty, allowed kinds
are inferred from the listener protocol.

Its fields are described once, on the [[]KubernetesGatewayApiRouteGroupKind](dev.planton.kubernetes.KubernetesGatewayApiRouteGroupKind.md) page.

- rule: {"repeated":{"maxItems":"8"}}

## Used By

- KubernetesGateway
- KubernetesListenerSet
