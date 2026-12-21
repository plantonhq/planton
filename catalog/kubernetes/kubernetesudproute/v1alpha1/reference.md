# KubernetesUdpRoute

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

KubernetesUdpRouteSpec defines a Kubernetes Gateway API UDPRoute: a namespaced
set of rules that forward UDP datagrams arriving on a Gateway listener to
backend Services. A UDPRoute has no matching logic at all -- traffic on the
listener's port is forwarded to the rule's backends. The route attaches to a
Gateway listener of protocol UDP through parent_refs. Typical backends are
DNS servers, syslog collectors, game servers, and other datagram protocols.

100% fidelity with the upstream Gateway API v1.6.1 UDPRouteSpec
(kubernetes-sigs/gateway-api apis/v1/udproute_types.go), standard channel.
UDPRoute graduated to GA and is served as gateway.networking.k8s.io/v1 (it
was an experimental v1alpha2 resource in earlier releases). The experimental
CommonRouteSpec field useDefaultGateways is intentionally excluded: it is
absent from the standard-channel CRD, so it would have no deployable target.

UDPRoute is a layer-4 route: it has no hostnames, no matches, and no filters
(UDP has no connection or request structure to match on). Each rule simply
forwards to one or more backends, so it reuses the shared
KubernetesGatewayApiBackendRef directly rather than defining its own
per-route backend ref.

## Example

```yaml
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesUdpRoute
metadata:
  name: test-udp-route
spec:
  namespace:
    value: test-namespace
  parentRefs:
    - name:
        value: test-gateway
      sectionName: dns
      port: 53
  rules:
    - name: dns-forward
      backendRefs:
        - name:
            value: dns-backend
          port: 53
          weight: 90
        - name:
            value: dns-backend-canary
          port: 53
          weight: 10
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.parentRefs` | [`[]KubernetesGatewayApiParentReference`](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiParentReference.md) |  |  |  |
| `spec.rules` | `[]KubernetesUdpRouteRule` | yes |  |  |
| `spec.rules[].name` | `string` | yes |  |  |
| `spec.rules[].backendRefs` | [`[]KubernetesGatewayApiBackendRef`](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiBackendRef.md) | yes |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

Namespace in which the UDPRoute is created. Backends in other namespaces,
and Gateways in other namespaces, are subject to the usual same-namespace /
ReferenceGrant rules.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.parentRefs

[`[]KubernetesGatewayApiParentReference`](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiParentReference.md)

References to the parent resources (usually Gateways) this route attaches
to. Each parent must have a UDP listener that allows attachment from
UDPRoutes of this namespace. Each reference's name defaults to a
KubernetesGateway foreign key — wire it with valueFrom in an infra chart
and the route deploys after its Gateway.

Flattened from the upstream CommonRouteSpec.

Its fields are described once, on the [[]KubernetesGatewayApiParentReference](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiParentReference.md) page.

- rule: {"repeated":{"maxItems":"32"}}

### spec.rules

`[]KubernetesUdpRouteRule` · required

Routing rules. Each rule forwards matching datagrams to one or more
backends. At least one rule is required; upstream allows up to 16.

- rule: {"repeated":{"minItems":"1","maxItems":"16"}}

### spec.rules[].name

`string` · required · optional (explicit presence)

Name of the route rule; must be unique within the route if set. Upstream
support level: Extended.

Upstream SectionName constraints: 1-253 chars, lowercase RFC 1123 subdomain.
Pattern: ^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$

- rule: {"string":{"minLen":"1","maxLen":"253","pattern":"^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$"}}

### spec.rules[].backendRefs

[`[]KubernetesGatewayApiBackendRef`](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiBackendRef.md) · required

Backends matching datagrams are forwarded to. When multiple backends are
given, traffic is split by weight. At least one backend is required.
Upstream support level: Core for Kubernetes Service. Each backend's name
defaults to a KubernetesService foreign key — wire it with valueFrom in an
infra chart and the route deploys after its backend.

Its fields are described once, on the [[]KubernetesGatewayApiBackendRef](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiBackendRef.md) page.

- rule: {"repeated":{"minItems":"1","maxItems":"16"}}

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesUdpRoute, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.route_name` | `string` | Name of the created UDPRoute (equals metadata.name). In InfraCharts this orders the route after the Gateway and backends it references. |
| `status.outputs.namespace` | `string` | Namespace the UDPRoute was created in (the resolved spec.namespace). Cross-namespace parent and backend references from this route are subject to ReferenceGrant rules relative to this value. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.parentRefs[].name` | KubernetesGateway | `status.outputs.gateway_name` |
| `spec.rules[].backendRefs[].name` | KubernetesService | `status.outputs.service_name` |

## See Also

- [Overview](../README.md)
