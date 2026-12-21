# KubernetesGatewayApiSecretObjectReference

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesGatewayApiSecretObjectReference` -- described once here; every kind that holds it links to this page.

KubernetesGatewayApiSecretObjectReference identifies a Secret-like API
object including its namespace.

Upstream: SecretObjectReference in apis/v1/object_reference_types.go

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `group` | `string` |  |  |  |
| `kind` | `string` | yes |  |  |
| `name` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `namespace` | `string` |  |  |  |

## Field Details

### group

`string` · optional (explicit presence)

Group of the referent. Empty string infers the core API group.

Upstream default: "" (core API group)
Group pattern: empty or an RFC 1123 subdomain (max 253).

- rule: {"string":{"maxLen":"253","pattern":"^$|^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$"}}

### kind

`string` · required · optional (explicit presence)

Kind of the referent.

Upstream default: "Secret"
Kind pattern: 1-63 chars, ^[a-zA-Z]([-a-zA-Z0-9]*[a-zA-Z0-9])?$

- rule: {"string":{"minLen":"1","maxLen":"63","pattern":"^[a-zA-Z]([-a-zA-Z0-9]*[a-zA-Z0-9])?$"}}

### name

`string | valueFrom` · required

Name of the referent. Defaults to a KubernetesSecret foreign key. The
Secret is typically produced by cert-manager: reference a
KubernetesCertificate's status.outputs.secret_name with valueFrom to wire
a certificate the moment it is issued, or a KubernetesSecret directly for
externally provisioned material. Pass the literal name with `value:` when
the Secret is not Planton-managed.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### namespace

`string` · optional (explicit presence)

Namespace of the referenced object. When unspecified, the local namespace
is inferred. Cross-namespace references require a ReferenceGrant.

## Used By

- KubernetesGateway
- KubernetesListenerSet
