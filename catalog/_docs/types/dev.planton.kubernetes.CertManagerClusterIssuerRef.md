# CertManagerClusterIssuerRef

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerClusterIssuerRef` -- described once here; every kind that holds it links to this page.

Reference to a cluster-scoped cert-manager ClusterIssuer.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string \| valueFrom` | yes |  | KubernetesClusterIssuer (`status.outputs.cluster_issuer_name`) |

## Field Details

### name

`string | valueFrom` · required

ClusterIssuer name. Accepts a literal name or a reference to a
KubernetesClusterIssuer resource.

- references: KubernetesClusterIssuer (`status.outputs.cluster_issuer_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesClusterIssuer, name: <that resource's name>, fieldPath: status.outputs.cluster_issuer_name}}

## Used By

- KubernetesKeda
- KubernetesMetricsServer
