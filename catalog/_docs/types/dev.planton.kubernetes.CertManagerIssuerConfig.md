# CertManagerIssuerConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerIssuerConfig` -- described once here; every kind that holds it links to this page.

Shared cert-manager issuer configuration used by both KubernetesClusterIssuer
(cluster-scoped) and KubernetesIssuer (namespace-scoped). Upstream cert-manager
deliberately gives ClusterIssuer and Issuer an IDENTICAL spec — the only
difference is scope: a ClusterIssuer signs Certificates in every namespace,
an Issuer signs only in its own. Sharing one message set here keeps that
guarantee structural: the two kinds can never drift apart field-by-field.

An issuer answers exactly one question: WHO signs certificates, and HOW.
Four signing backends are modeled (matching upstream cert-manager.io/v1):

  | Backend     | Signs with                                   | Typical use |
  |-------------|----------------------------------------------|-------------|
  | acme        | A public CA speaking the ACME protocol       | Public TLS (Let's Encrypt, ZeroSSL, Google CA) |
  | ca          | A CA keypair stored in a Kubernetes Secret   | Internal PKI, mTLS between services |
  | self_signed | The certificate's own key (self-signed)      | Bootstrapping a root CA; dev/test |
  | vault       | HashiCorp Vault / OpenBao PKI secrets engine | Centralized enterprise PKI |

The upstream Venafi backend is deliberately not modeled: it drives a
proprietary commercial platform (Venafi TPP / Venafi-as-a-Service) and is
better served by that platform's own tooling.

CREDENTIAL MODEL: wherever upstream expects a `secretRef` to a Kubernetes
Secret holding a credential (a Cloudflare token, an AWS secret key, a TSIG
key), the Planton spec accepts the credential VALUE directly, marked
sensitive. The IaC modules materialize each credential as a Kubernetes
Secret (named "<resource-name>-<purpose>") in the namespace cert-manager
reads issuer secrets from, and wire the CR's secretRef to it — identical on
both engines. Declaring the credential in one place beats pre-creating
Secrets by hand; platform-side secret handling keeps the value out of
rendered manifests.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `acme` | [`CertManagerAcmeConfig`](dev.planton.kubernetes.CertManagerAcmeConfig.md) |  |  |  |
| `ca` | [`CertManagerCaConfig`](dev.planton.kubernetes.CertManagerCaConfig.md) |  |  |  |
| `selfSigned` | [`CertManagerSelfSignedConfig`](dev.planton.kubernetes.CertManagerSelfSignedConfig.md) |  |  |  |
| `vault` | [`CertManagerVaultConfig`](dev.planton.kubernetes.CertManagerVaultConfig.md) |  |  |  |

## Field Details

### acme

[`CertManagerAcmeConfig`](dev.planton.kubernetes.CertManagerAcmeConfig.md)

ACME (RFC 8555): obtain certificates from a public CA such as
Let's Encrypt by proving control of the requested names.

Its fields are described once, on the [CertManagerAcmeConfig](dev.planton.kubernetes.CertManagerAcmeConfig.md) page.

### ca

[`CertManagerCaConfig`](dev.planton.kubernetes.CertManagerCaConfig.md)

CA: sign certificates with a CA certificate + private key stored in a
Kubernetes Secret (typically created by a KubernetesCertificate with
is_ca=true and a self_signed issuer — the standard internal-PKI bootstrap).

Its fields are described once, on the [CertManagerCaConfig](dev.planton.kubernetes.CertManagerCaConfig.md) page.

### selfSigned

[`CertManagerSelfSignedConfig`](dev.planton.kubernetes.CertManagerSelfSignedConfig.md)

SelfSigned: certificates are signed by their own private key. No
external authority involved — browsers will not trust these. Used to
create root CAs and for development.

Its fields are described once, on the [CertManagerSelfSignedConfig](dev.planton.kubernetes.CertManagerSelfSignedConfig.md) page.

### vault

[`CertManagerVaultConfig`](dev.planton.kubernetes.CertManagerVaultConfig.md)

Vault: certificates are signed by a HashiCorp Vault (or OpenBao) PKI
secrets engine.

Its fields are described once, on the [CertManagerVaultConfig](dev.planton.kubernetes.CertManagerVaultConfig.md) page.

- rule: Vault authentication is required — choose token (static Vault token), app_role (AppRole role_id + secret_id), or kubernetes (the cluster's ServiceAccount token via Vault's Kubernetes auth method, the keyless path)

## Validation Rules

- `issuer.backend_required`: An issuer backend must be selected — choose 'acme' for public TLS certificates (e.g. Let's Encrypt), 'ca' to sign with a CA keypair from a Kubernetes Secret, 'self_signed' to bootstrap a CA chain or for development, or 'vault' for a Vault/OpenBao PKI engine

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
