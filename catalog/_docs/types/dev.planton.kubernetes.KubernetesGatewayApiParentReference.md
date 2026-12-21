# KubernetesGatewayApiParentReference

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesGatewayApiParentReference` -- described once here; every kind that holds it links to this page.

KubernetesGatewayApiParentReference identifies an API object (usually a
Gateway) that can be considered a parent of a route resource.

Upstream: ParentReference in apis/v1/shared_types.go

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `group` | `string` |  |  |  |
| `kind` | `string` | yes |  |  |
| `namespace` | `string` |  |  |  |
| `name` | `string \| valueFrom` | yes |  | KubernetesGateway (`status.outputs.gateway_name`) |
| `sectionName` | `string` | yes |  |  |
| `port` | `int32` |  |  |  |

## Field Details

### group

`string` · optional (explicit presence)

Group of the referent.
When unspecified, "gateway.networking.k8s.io" is inferred.
Set to "" (empty string) for the core API group.

Upstream default: "gateway.networking.k8s.io"
Group pattern: empty or an RFC 1123 subdomain (max 253).

- rule: {"string":{"maxLen":"253","pattern":"^$|^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$"}}

### kind

`string` · required · optional (explicit presence)

Kind of the referent.
Core parent kinds: Gateway (Gateway conformance), Service (Mesh conformance).

Upstream default: "Gateway"
Kind pattern: 1-63 chars, ^[a-zA-Z]([-a-zA-Z0-9]*[a-zA-Z0-9])?$

- rule: {"string":{"minLen":"1","maxLen":"63","pattern":"^[a-zA-Z]([-a-zA-Z0-9]*[a-zA-Z0-9])?$"}}

### namespace

`string` · optional (explicit presence)

Namespace of the referent. When unspecified, refers to the local
namespace of the Route. Cross-namespace references require a
ReferenceGrant in the target namespace.

### name

`string | valueFrom` · required

Name of the referent. Defaults to a KubernetesGateway foreign key: in an
infra chart, wire it with valueFrom against the Gateway resource and the
route deploys after (and follows renames of) its Gateway. When the parent
is not a Planton-managed Gateway (a ListenerSet, a mesh Service, or an
externally created Gateway), pass the literal name with `value:`.

- references: KubernetesGateway (`status.outputs.gateway_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesGateway, name: <that resource's name>, fieldPath: status.outputs.gateway_name}}

### sectionName

`string` · required · optional (explicit presence)

Name of a section within the target resource (e.g., a Gateway Listener
name). When unspecified, references the entire resource.

SectionName pattern: 1-253 chars, RFC 1123 subdomain
^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$

- rule: {"string":{"minLen":"1","maxLen":"253","pattern":"^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$"}}

### port

`int32` · optional (explicit presence)

Network port this Route targets on the parent resource.

- rule: {"int32":{"lte":65535,"gte":1}}

## Used By

- KubernetesGrpcRoute
- KubernetesHttpRoute
- KubernetesTcpRoute
- KubernetesTlsRoute
- KubernetesUdpRoute
