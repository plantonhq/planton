# KubernetesGatewayApiBackendRef

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesGatewayApiBackendRef` -- described once here; every kind that holds it links to this page.

KubernetesGatewayApiBackendRef defines how a Route should forward a request
to a Kubernetes resource. Flattens BackendObjectReference fields plus weight.

Upstream: BackendRef in apis/v1/shared_types.go (embeds BackendObjectReference).
This is the canonical shared backend reference reused directly by the
filter-less route kinds (KubernetesTcpRoute, KubernetesTlsRoute). The
filter-carrying routes (HttpRoute, GrpcRoute) instead flatten their own
per-route backend ref because each backend additionally carries filters.

Field validations mirror the upstream kubebuilder markers on
BackendObjectReference (group/kind patterns + bounds). Every shared
reference type in this file carries these same group/kind rules, so the
family is uniform. namespace is intentionally left unconstrained across all
of them — a deliberate family-wide convention, not a per-type gap.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `group` | `string` |  |  |  |
| `kind` | `string` | yes |  |  |
| `name` | `string \| valueFrom` | yes |  | KubernetesService (`status.outputs.service_name`) |
| `namespace` | `string` |  |  |  |
| `port` | `int32` |  |  |  |
| `weight` | `int32` |  |  |  |

## Field Details

### group

`string` · optional (explicit presence)

Group of the referent. Empty string infers the core API group.

Upstream default: "" (core API group).
Group pattern: empty or an RFC 1123 subdomain (max 253).

- rule: {"string":{"maxLen":"253","pattern":"^$|^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$"}}

### kind

`string` · required · optional (explicit presence)

Kind of the referent.

Upstream default: "Service".
Kind pattern: 1-63 chars, ^[a-zA-Z]([-a-zA-Z0-9]*[a-zA-Z0-9])?$

- rule: {"string":{"minLen":"1","maxLen":"63","pattern":"^[a-zA-Z]([-a-zA-Z0-9]*[a-zA-Z0-9])?$"}}

### name

`string | valueFrom` · required

Name of the referent. Defaults to a KubernetesService foreign key: in an
infra chart, wire it with valueFrom against the backend Service and the
route deploys after its backend. When the backend is not a
Planton-managed Service (a custom backend kind, or a Service created
outside Planton), pass the literal name with `value:`.

- references: KubernetesService (`status.outputs.service_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesService, name: <that resource's name>, fieldPath: status.outputs.service_name}}

### namespace

`string` · optional (explicit presence)

Namespace of the backend. When unspecified, the local namespace is inferred.
Cross-namespace references require a ReferenceGrant.

### port

`int32` · optional (explicit presence)

Destination port number. Required when the referent is a core Service.

- rule: {"int32":{"lte":65535,"gte":1}}

### weight

`int32` · optional (explicit presence)

Proportion of requests forwarded to this backend, computed as
weight/(sum of all weights). Unspecified defaults to 1.

Upstream default: 1

- rule: {"int32":{"lte":1000000,"gte":0}}

## Used By

- KubernetesTcpRoute
- KubernetesTlsRoute
- KubernetesUdpRoute
