# KubernetesListenerSet

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

KubernetesListenerSetSpec defines a Kubernetes Gateway API ListenerSet: a
namespaced set of additional listeners merged into an existing Gateway.
ListenerSets let teams attach their own listeners (ports, hostnames, TLS
certificates) to a centrally managed Gateway without editing the Gateway
itself — the per-tenant/per-team delegation model for shared gateways.

The parent Gateway must explicitly opt in through its allowed_listeners
configuration (Gateways allow NO ListenerSet attachment by default). Routes
can attach to a ListenerSet by naming it as a parentRef, optionally
targeting a specific listener with sectionName.

100% fidelity with the upstream Gateway API v1.6.1 ListenerSetSpec
(kubernetes-sigs/gateway-api apis/v1/listenerset_types.go), standard
channel, served as gateway.networking.k8s.io/v1 (ListenerSet graduated to
the standard channel in the v1.5 release).

The listener entries reuse the shared Gateway API listener building blocks
(TLS config, allowed routes) — upstream uses the same types for Gateway
listeners and ListenerSet entries, so the shared messages make drift
between the two kinds structurally impossible.

## Example

```yaml
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesListenerSet
metadata:
  name: test-listener-set
spec:
  namespace:
    value: test-namespace
  parentRef:
    name:
      value: test-gateway
    namespace: gateway-namespace
  listeners:
    - name: tenant-https
      hostname: tenant.example.com
      port: 443
      protocol: HTTPS
      tls:
        mode: Terminate
        certificateRefs:
          - name:
              value: tenant-tls-cert
        options:
          example.com/minimum-tls-version: "1.3"
      allowedRoutes:
        namespaces:
          from: Selector
          selector:
            matchLabels:
              team: tenant
            matchExpressions:
              - key: environment
                operator: In
                values:
                  - staging
                  - production
        kinds:
          - kind: HTTPRoute
    - name: tenant-tls-passthrough
      hostname: db.tenant.example.com
      port: 8443
      protocol: TLS
      tls:
        mode: Passthrough
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.parentRef` | [`KubernetesGatewayApiParentGatewayReference`](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiParentGatewayReference.md) | yes |  |  |
| `spec.listeners` | `[]KubernetesListenerSetListener` | yes |  |  |
| `spec.listeners[].name` | `string` | yes |  |  |
| `spec.listeners[].hostname` | `string` | yes |  |  |
| `spec.listeners[].port` | `int32` | yes |  |  |
| `spec.listeners[].protocol` | `string` | yes |  |  |
| `spec.listeners[].tls` | [`KubernetesGatewayApiListenerTlsConfig`](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiListenerTlsConfig.md) |  |  |  |
| `spec.listeners[].allowedRoutes` | [`KubernetesGatewayApiAllowedRoutes`](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiAllowedRoutes.md) |  |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

Namespace in which the ListenerSet is created. The parent Gateway must
allow attachment from this namespace (allowed_listeners.namespaces); a
ListenerSet can reference TLS Secrets in its OWN namespace without a
ReferenceGrant, but not the parent Gateway's.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.parentRef

[`KubernetesGatewayApiParentGatewayReference`](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiParentGatewayReference.md) · required

Reference to the Gateway these listeners attach to. The Gateway merges
listeners from itself and all attached ListenerSets (its own listeners
take precedence, then ListenerSets by creation time, then alphabetical
namespace/name order). The reference's name defaults to a
KubernetesGateway foreign key — wire it with valueFrom in an infra chart
and the ListenerSet deploys after its Gateway.

Its fields are described once, on the [KubernetesGatewayApiParentGatewayReference](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiParentGatewayReference.md) page.

- rule: {"required":true}

### spec.listeners

`[]KubernetesListenerSetListener` · required

Listeners merged into the parent Gateway. Each listener defines a port,
protocol, and optional TLS and hostname — the same shape as a Gateway's
own listeners. At least one listener is required; up to 64.

- rule: {"repeated":{"minItems":"1","maxItems":"64"}}
- rule: tls must not be set when protocol is HTTP, TCP, or UDP
- rule: tls mode must be Terminate (or left unset) when protocol is HTTPS
- rule: tls and tls.mode must be set when protocol is TLS
- rule: hostname must not be set when protocol is TCP or UDP

### spec.listeners[].name

`string` · required

Name of the listener; must be unique within this ListenerSet. Routes
attach to a specific listener by this name (parentRef.sectionName against
the ListenerSet). It does NOT need to be unique across the parent Gateway
and its other ListenerSets.

Upstream SectionName constraints: 1-253 chars; lowercase RFC 1123
subdomain. Pattern: ^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$

- rule: {"required":true,"string":{"minLen":"1","maxLen":"253","pattern":"^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$"}}

### spec.listeners[].hostname

`string` · required · optional (explicit presence)

Virtual hostname to match for protocols that support it (HTTP, HTTPS, TLS).
When unset, all hostnames match. A leading wildcard label (for example
"*.example.com") is a suffix match. Ignored for TCP and UDP. For TLS
listeners, the SNI-to-certificate association is derived from this value.

Upstream Hostname constraints: 1-253 chars. Pattern (wildcard prefix
allowed): ^(\*\.)?[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$

- rule: {"string":{"minLen":"1","maxLen":"253","pattern":"^(\\*\\.)?[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$"}}

### spec.listeners[].port

`int32` · required

Network port this listener binds. Multiple listeners may share a port
subject to the distinctness rules above.

- rule: {"required":true,"int32":{"lte":65535,"gte":1}}

### spec.listeners[].protocol

`string` · required

Application protocol the listener accepts. Core values are HTTP, HTTPS,
TLS, TCP, and UDP. Implementation-specific protocols use a domain-prefixed
path such as "example.com/my-protocol".

Upstream ProtocolType is an open set validated by pattern (not a closed
enum), so custom domain-prefixed protocols remain valid.
Pattern: ^[a-zA-Z0-9]([-a-zA-Z0-9]*[a-zA-Z0-9])?$|<domain>/<path>

- rule: {"required":true,"string":{"minLen":"1","maxLen":"255","pattern":"^[a-zA-Z0-9]([-a-zA-Z0-9]*[a-zA-Z0-9])?$|[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*\\/[A-Za-z0-9]+$"}}

### spec.listeners[].tls

[`KubernetesGatewayApiListenerTlsConfig`](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiListenerTlsConfig.md)

TLS configuration for this listener. Required for HTTPS and TLS protocols;
must be absent for HTTP, TCP, and UDP (enforced above). Certificate
references default to KubernetesSecret foreign keys — wire valueFrom
against a KubernetesCertificate's status.outputs.secret_name to terminate
with cert-manager-issued material. Shared Gateway API type (also used by
KubernetesGateway listeners).

Its fields are described once, on the [KubernetesGatewayApiListenerTlsConfig](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiListenerTlsConfig.md) page.

- rule: certificate_refs or options must be provided when tls mode is Terminate (the default)

### spec.listeners[].allowedRoutes

[`KubernetesGatewayApiAllowedRoutes`](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiAllowedRoutes.md)

Restricts which Routes (by kind and namespace) may attach to this
listener. When unset, the controller selects routes by listener protocol
and — for ListenerSets — the ListenerSet's OWN namespace by default.
Shared Gateway API type (also used by KubernetesGateway listeners).

Its fields are described once, on the [KubernetesGatewayApiAllowedRoutes](../../../_docs/types/dev.planton.kubernetes.KubernetesGatewayApiAllowedRoutes.md) page.

## Validation Rules

- `listener_set.listener_names_unique`: each listener name must be unique within the ListenerSet
- `listener_set.listener_port_protocol_hostname_unique`: each listener must have a unique combination of port, protocol, and hostname

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesListenerSet, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.listener_set_name` | `string` | Name of the created ListenerSet (equals metadata.name). Routes reference this name in their parent_refs (kind: ListenerSet) to attach to the merged listeners. |
| `status.outputs.namespace` | `string` | Namespace the ListenerSet was created in (the resolved spec.namespace). |
| `status.outputs.gateway_name` | `string` | Name of the parent Gateway the listeners attach to (the resolved spec.parent_ref.name). Exposed so downstream resources can follow the chain to the Gateway without re-resolving the reference. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.parentRef.name` | KubernetesGateway | `status.outputs.gateway_name` |
| `spec.listeners[].tls.certificateRefs[].name` | KubernetesSecret | `status.outputs.secret_name` |

## See Also

- [Overview](../README.md)
