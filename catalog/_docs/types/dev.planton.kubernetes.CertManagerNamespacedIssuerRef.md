# CertManagerNamespacedIssuerRef

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerNamespacedIssuerRef` -- described once here; every kind that holds it links to this page.

Reference to a namespace-scoped cert-manager Issuer.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string \| valueFrom` | yes |  | KubernetesIssuer (`status.outputs.issuer_name`) |

## Field Details

### name

`string | valueFrom` · required

Issuer name. Accepts a literal name or a reference to a KubernetesIssuer
resource.

- references: KubernetesIssuer (`status.outputs.issuer_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesIssuer, name: <that resource's name>, fieldPath: status.outputs.issuer_name}}

## Used By

- KubernetesKeda
- KubernetesMetricsServer
