# CertManagerIssuerRef

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerIssuerRef` -- described once here; every kind that holds it links to this page.

CertManagerIssuerRef names an existing cert-manager issuer that signs a
component's own certificates (a webhook's or an API server's serving
certificate), by grain: a namespaced Issuer, which must live in the
component's installation namespace, or a cluster-scoped ClusterIssuer. The
grain is the arm, so every reader -- the reference picker, the dependency
graph, the modules -- knows which issuer kind a literal name or a
reference means.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `issuer` | [`CertManagerNamespacedIssuerRef`](dev.planton.kubernetes.CertManagerNamespacedIssuerRef.md) |  |  |  |
| `clusterIssuer` | [`CertManagerClusterIssuerRef`](dev.planton.kubernetes.CertManagerClusterIssuerRef.md) |  |  |  |

## Field Details

### issuer

[`CertManagerNamespacedIssuerRef`](dev.planton.kubernetes.CertManagerNamespacedIssuerRef.md)

A namespaced Issuer in the installation namespace, by name.

Its fields are described once, on the [CertManagerNamespacedIssuerRef](dev.planton.kubernetes.CertManagerNamespacedIssuerRef.md) page.

### clusterIssuer

[`CertManagerClusterIssuerRef`](dev.planton.kubernetes.CertManagerClusterIssuerRef.md)

A cluster-scoped ClusterIssuer, by name.

Its fields are described once, on the [CertManagerClusterIssuerRef](dev.planton.kubernetes.CertManagerClusterIssuerRef.md) page.

## Validation Rules

- `issuer_ref.one_required`: An issuer is required -- choose 'issuer' (a namespaced Issuer in the installation namespace) or 'cluster_issuer' (a cluster-scoped ClusterIssuer)

## Used By

- KubernetesKeda
- KubernetesMetricsServer
