# KubernetesIssuer

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**KubernetesIssuerSpec** creates one cert-manager Issuer — a
NAMESPACE-SCOPED certificate authority front-end. Only Certificate
resources in the same namespace can request certificates from it, and every
Secret it needs (credentials, CA keypairs) must live in that same
namespace. The Issuer is named after this resource (`metadata.name`).

Issuer vs ClusterIssuer: identical signing capabilities (the config message
is shared), different scope. The namespace scope is the point: a team's CA
keypair and DNS credentials stay readable only inside the team's namespace,
instead of being trusted cluster-wide. Common namespace-scoped patterns:

  - Internal PKI per namespace: a self_signed root + a ca issuer signing
    service certificates (the standard mTLS bootstrap).
  - A team-owned ACME issuer whose DNS credentials must not be shared
    cluster-wide.

Requires cert-manager (KubernetesCertManager) on the cluster.

## Example

```yaml
# Full-surface manifest for offline module proofs (tofu validate/plan and
# pulumi preview). Exercises the Vault backend (the arm the ClusterIssuer
# hack manifest does not) with AppRole auth; both engines must render an
# identical CR + credential Secret from it.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesIssuer
metadata:
  name: test-issuer
spec:
  namespace:
    value: team-a
  config:
    vault:
      server: https://vault.example.com:8200
      path: pki_int/sign/example-dot-com
      vaultNamespace: platform
      serverName: vault.example.com
      appRoleAuth:
        path: approle
        roleId: test-role-id
        secretId: test-secret-id
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.config` | [`CertManagerIssuerConfig`](../../../_docs/types/dev.planton.kubernetes.CertManagerIssuerConfig.md) | yes |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

Namespace the Issuer is created in — the same namespace its Certificates
and credential Secrets must live in. Accepts a literal namespace name or
a reference to a KubernetesNamespace resource.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.config

[`CertManagerIssuerConfig`](../../../_docs/types/dev.planton.kubernetes.CertManagerIssuerConfig.md) · required

The signing backend and its configuration — ACME (public CAs like
Let's Encrypt), CA (sign with a Secret-held keypair), SelfSigned
(bootstrap/dev), or Vault (Vault/OpenBao PKI). Credential Secrets are
materialized in the Issuer's own namespace.

Its fields are described once, on the [CertManagerIssuerConfig](../../../_docs/types/dev.planton.kubernetes.CertManagerIssuerConfig.md) page.

- rule: {"required":true}
- rule: An issuer backend must be selected — choose 'acme' for public TLS certificates (e.g. Let's Encrypt), 'ca' to sign with a CA keypair from a Kubernetes Secret, 'self_signed' to bootstrap a CA chain or for development, or 'vault' for a Vault/OpenBao PKI engine

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesIssuer, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.namespace` | `string` | Namespace where the Issuer was created. |
| `status.outputs.issuer_name` | `string` | Issuer resource name (equals metadata.name). Use in Certificate issuerRef.name when issuerRef.kind=Issuer. |
| `status.outputs.acme_account_key_secret_name` | `string` | Name of the ACME account private key Secret cert-manager creates in the Issuer's namespace. Empty for non-ACME backends. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
| `spec.config.acme.solvers[].dns01.route53.serviceAccount.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.config.ca.caSecretName` | KubernetesCertificate | `status.outputs.secret_name` |
| `spec.config.vault.kubernetesAuth.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| KubernetesCertificate | `spec.issuerRef.issuer.name` | `status.outputs.issuer_name` |
| KubernetesKeda | `spec.certificates.certManagerIssuer.issuer.name` | `status.outputs.issuer_name` |
| KubernetesMetricsServer | `spec.tls.certManagerIssuer.issuer.name` | `status.outputs.issuer_name` |
| KubernetesMongodb | `spec.tls.issuerConf.name` | `status.outputs.issuer_name` |

## See Also

- [Overview](../README.md)
