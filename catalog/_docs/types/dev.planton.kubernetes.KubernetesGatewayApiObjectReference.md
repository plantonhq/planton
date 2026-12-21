# KubernetesGatewayApiObjectReference

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesGatewayApiObjectReference` -- described once here; every kind that holds it links to this page.

KubernetesGatewayApiObjectReference identifies an API object including its
namespace. Group and Kind are required (value types, not pointers upstream).

Upstream: ObjectReference in apis/v1/object_reference_types.go

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `group` | `string` | yes |  |  |
| `kind` | `string` | yes |  |  |
| `name` | `string \| valueFrom` | yes |  | KubernetesConfigMap (`status.outputs.configmap_name`) |
| `namespace` | `string` |  |  |  |

## Field Details

### group

`string` · required · optional (explicit presence)

Group of the referent. Empty string infers the core API group
(e.g. for ConfigMap CA bundles).

Upstream requires the KEY to be present, but its Group type explicitly
allows the empty value -- so this is a proto3 `optional` string with a
presence `required` rule: it must be SET (and is therefore emitted to
the rendered CR, whose CRD rejects a missing key) but may be empty.
The `optional` is what keeps the projection faithful: protojson omits
unset proto3 scalars, so a non-optional empty-string group would be
dropped from the manifest and rejected by the API server.

Group pattern: empty or an RFC 1123 subdomain (max 253).

- rule: {"required":true,"string":{"maxLen":"253","pattern":"^$|^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$"}}

### kind

`string` · required

Kind of the referent (e.g., "ConfigMap" or "Service").

Upstream models Kind as a required value type.
Kind pattern: 1-63 chars, ^[a-zA-Z]([-a-zA-Z0-9]*[a-zA-Z0-9])?$

- rule: {"required":true,"string":{"minLen":"1","maxLen":"63","pattern":"^[a-zA-Z]([-a-zA-Z0-9]*[a-zA-Z0-9])?$"}}

### name

`string | valueFrom` · required

Name of the referent. Defaults to a KubernetesConfigMap foreign key (this
reference's primary use is CA-bundle ConfigMaps for client-certificate
validation): wire it with valueFrom against the ConfigMap resource, or
pass the literal name with `value:` when the object is a different kind
or not Planton-managed.

- references: KubernetesConfigMap (`status.outputs.configmap_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesConfigMap, name: <that resource's name>, fieldPath: status.outputs.configmap_name}}

### namespace

`string` · optional (explicit presence)

Namespace of the referenced object. When unspecified, the local namespace
is inferred. Cross-namespace references require a ReferenceGrant.

## Used By

- KubernetesGateway
