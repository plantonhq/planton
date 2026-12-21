# KubernetesPerconaMongodbApiIssuerReference

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiIssuerReference` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiIssuerReference names the cert-manager issuer
that signs the cluster's TLS certificates. Faithful to upstream
(cert-manager's IssuerReference).

Leave it unset and the operator creates its own CA issuer in the cluster's
namespace. Name an issuer you manage to put the certificates under your own
PKI.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string \| valueFrom` | yes |  | KubernetesIssuer (`status.outputs.issuer_name`), KubernetesClusterIssuer (`status.outputs.cluster_issuer_name`) |
| `kind` | `string` |  |  |  |
| `group` | `string` |  |  |  |

## Field Details

### name

`string | valueFrom` · required

The issuer's name. A KubernetesIssuer in the cluster's namespace by
default, or a KubernetesClusterIssuer when `kind` is ClusterIssuer.

- references: KubernetesIssuer (`status.outputs.issuer_name`), KubernetesClusterIssuer (`status.outputs.cluster_issuer_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesIssuer, name: <that resource's name>, fieldPath: status.outputs.issuer_name}}

### kind

`string`

Issuer or ClusterIssuer. The operator defaults it to Issuer.

### group

`string`

The issuer's API group. The operator defaults it to cert-manager.io.

## Used By

- KubernetesMongodb
