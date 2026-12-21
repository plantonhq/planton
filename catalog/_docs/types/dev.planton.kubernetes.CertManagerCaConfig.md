# CertManagerCaConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerCaConfig` -- described once here; every kind that holds it links to this page.

CA issuer configuration: sign with a CA keypair stored in a Kubernetes
Secret (keys tls.crt + tls.key). The Secret must live in the namespace
cert-manager reads issuer secrets from (the cert-manager
cluster-resource namespace for a ClusterIssuer; the Issuer's own
namespace for an Issuer).

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `caSecretName` | `string \| valueFrom` | yes |  | KubernetesCertificate (`status.outputs.secret_name`) |
| `crlDistributionPoints` | `[]string` |  |  |  |
| `ocspServers` | `[]string` |  |  |  |
| `issuingCertificateUrls` | `[]string` |  |  |  |

## Field Details

### caSecretName

`string | valueFrom` · required

Name of the Secret holding the CA certificate and key. Typically the
output of a KubernetesCertificate with is_ca=true — reference its
status.outputs.secret_name to compose the standard CA-chain bootstrap.

- references: KubernetesCertificate (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesCertificate, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### crlDistributionPoints

`[]string`

CRL distribution point URLs stamped into issued certificates.

### ocspServers

`[]string`

OCSP responder URLs stamped into issued certificates.

### issuingCertificateUrls

`[]string`

CA-issuers URLs (Authority Information Access) stamped into issued
certificates, pointing at the CA certificate for chain building.

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
