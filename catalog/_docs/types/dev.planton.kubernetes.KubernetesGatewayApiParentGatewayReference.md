# KubernetesGatewayApiParentGatewayReference

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesGatewayApiParentGatewayReference` -- described once here; every kind that holds it links to this page.

KubernetesGatewayApiParentGatewayReference identifies the Gateway a
ListenerSet attaches its listeners to. Unlike the route-side
ParentReference it has no section_name or port — a ListenerSet always
attaches to the Gateway as a whole.

Upstream: ParentGatewayReference in apis/v1/listenerset_types.go

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `group` | `string` |  |  |  |
| `kind` | `string` | yes |  |  |
| `namespace` | `string` | yes |  |  |
| `name` | `string \| valueFrom` | yes |  | KubernetesGateway (`status.outputs.gateway_name`) |

## Field Details

### group

`string` · optional (explicit presence)

Group of the referent.

Upstream default: "gateway.networking.k8s.io"
Group pattern: empty or an RFC 1123 subdomain (max 253).

- rule: {"string":{"maxLen":"253","pattern":"^$|^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$"}}

### kind

`string` · required · optional (explicit presence)

Kind of the referent.

Upstream default: "Gateway"
Kind pattern: 1-63 chars, ^[a-zA-Z]([-a-zA-Z0-9]*[a-zA-Z0-9])?$

- rule: {"string":{"minLen":"1","maxLen":"63","pattern":"^[a-zA-Z]([-a-zA-Z0-9]*[a-zA-Z0-9])?$"}}

### namespace

`string` · required · optional (explicit presence)

Namespace of the referent. When unspecified, the ListenerSet's own
namespace is assumed. The parent Gateway must allow attachment from the
ListenerSet's namespace via its allowed_listeners configuration.

- rule: {"string":{"minLen":"1","maxLen":"63","pattern":"^[a-z0-9]([-a-z0-9]*[a-z0-9])?$"}}

### name

`string | valueFrom` · required

Name of the parent Gateway. Defaults to a KubernetesGateway foreign key:
in an infra chart, wire it with valueFrom against the Gateway resource so
the ListenerSet deploys after its Gateway. Pass the literal name with
`value:` when the Gateway is not Planton-managed.

- references: KubernetesGateway (`status.outputs.gateway_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesGateway, name: <that resource's name>, fieldPath: status.outputs.gateway_name}}

## Used By

- KubernetesListenerSet
