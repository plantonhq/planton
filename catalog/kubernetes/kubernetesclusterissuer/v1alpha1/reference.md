# KubernetesClusterIssuer

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesClusterIssuerSpec** creates one cert-manager ClusterIssuer — a
cluster-scoped certificate authority front-end that Certificate resources in
ANY namespace can request signed certificates from. The ClusterIssuer is
named after this resource (`metadata.name`); Certificates select it by that
name, and ingress-shim annotations (`cert-manager.io/cluster-issuer`) use
the same name.

ClusterIssuer vs Issuer: identical signing capabilities (the config message
is shared), different scope. Use a ClusterIssuer for the platform-wide CA
(one "letsencrypt-production" serving every team); use a namespace-scoped
KubernetesIssuer when a namespace needs its own CA or its own credentials
blast radius.

Requires cert-manager (KubernetesCertManager) on the cluster — the
ClusterIssuer is a cert-manager custom resource, and credential Secrets
created for it must live in cert-manager's cluster-resource namespace,
which is where the controller reads secrets for cluster-scoped resources.

## Example

```yaml
# Full-surface manifest for offline module proofs (tofu validate/plan and
# pulumi preview). Exercises the ACME backend with EAB, selector-scoped
# solvers across DNS-01 providers, and an HTTP-01 ingress solver; both
# engines must render identical CR + credential Secrets from it.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesClusterIssuer
metadata:
  name: test-cluster-issuer
spec:
  certManagerNamespace:
    value: cert-manager
  config:
    acme:
      email: platform@example.com
      server: https://acme-staging-v02.api.letsencrypt.org/directory
      profile: tlsserver
      preferredChain: ISRG Root X1
      skipTlsVerify: false
      externalAccountBinding:
        keyId: eab-key-id-123
        hmacKey: dGVzdC1obWFjLWtleQ
      disableAccountKeyGeneration: false
      enableDurationFeature: true
      solvers:
        - selector:
            dnsZones:
              - example.com
          dns01:
            cnameStrategy: follow
            cloudflare:
              apiToken:
                token: test-cloudflare-token
        - selector:
            dnsZones:
              - example.org
            matchLabels:
              use-route53: "true"
          dns01:
            route53:
              region: us-east-1
              hostedZoneId: Z2E9THH2AEXAMPLE
              assumeRoleArn: arn:aws:iam::123456789012:role/dns01-cross-account
              staticCredentials:
                accessKeyId: AKIAEXAMPLE
                secretAccessKey: test-secret-access-key
        - selector:
            dnsNames:
              - www.example.net
          http01:
            ingress:
              ingressClassName: nginx
              serviceType: ClusterIP
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.certManagerNamespace` | `string \| valueFrom` | yes |  | KubernetesCertManager (`status.outputs.cluster_resource_namespace`) |
| `spec.config` | [`CertManagerIssuerConfig`](../../../_docs/types/dev.planton.kubernetes.CertManagerIssuerConfig.md) | yes |  |  |

## Field Details

### spec.certManagerNamespace

`string | valueFrom` · required

Namespace where cert-manager reads Secrets for cluster-scoped resources
(its "cluster resource namespace" — by default the namespace cert-manager
is installed in). Credential Secrets this resource materializes (API
tokens, static keys) are created here, and cert-manager stores ACME
account keys here. Accepts a literal namespace name or a reference to a
KubernetesCertManager resource's output.

- references: KubernetesCertManager (`status.outputs.cluster_resource_namespace`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesCertManager, name: <that resource's name>, fieldPath: status.outputs.cluster_resource_namespace}}

### spec.config

[`CertManagerIssuerConfig`](../../../_docs/types/dev.planton.kubernetes.CertManagerIssuerConfig.md) · required

The signing backend and its configuration — ACME (public CAs like
Let's Encrypt), CA (sign with a Secret-held keypair), SelfSigned
(bootstrap/dev), or Vault (Vault/OpenBao PKI).

Its fields are described once, on the [CertManagerIssuerConfig](../../../_docs/types/dev.planton.kubernetes.CertManagerIssuerConfig.md) page.

- rule: {"required":true}
- rule: An issuer backend must be selected — choose 'acme' for public TLS certificates (e.g. Let's Encrypt), 'ca' to sign with a CA keypair from a Kubernetes Secret, 'self_signed' to bootstrap a CA chain or for development, or 'vault' for a Vault/OpenBao PKI engine

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesClusterIssuer, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.cluster_issuer_name` | `string` | Name of the created ClusterIssuer (equals metadata.name). Use it in Certificate issuerRef.name (kind ClusterIssuer) and in the cert-manager.io/cluster-issuer ingress-shim annotation. |
| `status.outputs.secrets_namespace` | `string` | Namespace where credential Secrets for this issuer were materialized (cert-manager's cluster-resource namespace). |
| `status.outputs.acme_account_key_secret_name` | `string` | Name of the ACME account private key Secret cert-manager creates in the cluster-resource namespace. Empty for non-ACME backends. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.certManagerNamespace` | KubernetesCertManager | `status.outputs.cluster_resource_namespace` |
| `spec.config.acme.solvers[].dns01.route53.serviceAccount.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.config.ca.caSecretName` | KubernetesCertificate | `status.outputs.secret_name` |
| `spec.config.vault.kubernetesAuth.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| KubernetesCertificate | `spec.issuerRef.clusterIssuer.name` | `status.outputs.cluster_issuer_name` |
| KubernetesKeda | `spec.certificates.certManagerIssuer.clusterIssuer.name` | `status.outputs.cluster_issuer_name` |
| KubernetesKyverno | `spec.certificates.certManager.issuerName` | `metadata.name` |
| KubernetesMetricsServer | `spec.tls.certManagerIssuer.clusterIssuer.name` | `status.outputs.cluster_issuer_name` |
| KubernetesMongodb | `spec.tls.issuerConf.name` | `status.outputs.cluster_issuer_name` |
| KubernetesMysql | `spec.tls.issuer` | `metadata.name` |
| KubernetesStigmer | `spec.ingress.tls.issuer.name` | `status.outputs.cluster_issuer_name` |

## See Also

- [Overview](../README.md)
