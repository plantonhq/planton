# CertManagerAcmeConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerAcmeConfig` -- described once here; every kind that holds it links to this page.

ACME issuer configuration. cert-manager registers an ACME account with the
CA, then satisfies domain-ownership challenges through the configured
solvers whenever a Certificate is requested.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `email` | `string` | yes |  |  |
| `server` | `string` |  | `https://acme-v02.api.letsencrypt.org/directory` |  |
| `profile` | `string` |  |  |  |
| `preferredChain` | `string` |  |  |  |
| `caBundle` | `string` |  |  |  |
| `skipTlsVerify` | `bool` |  |  |  |
| `externalAccountBinding` | [`CertManagerAcmeExternalAccountBinding`](dev.planton.kubernetes.CertManagerAcmeExternalAccountBinding.md) |  |  |  |
| `disableAccountKeyGeneration` | `bool` |  |  |  |
| `enableDurationFeature` | `bool` |  |  |  |
| `solvers` | [`[]CertManagerAcmeSolver`](dev.planton.kubernetes.CertManagerAcmeSolver.md) | yes |  |  |

## Field Details

### email

`string` · required

Email registered with the ACME account — the CA sends certificate expiry
notices and account notifications here.

- rule: {"required":true}

### server

`string` · optional (explicit presence)

ACME directory URL. Defaults to Let's Encrypt production. Use the
Let's Encrypt staging endpoint
(https://acme-staging-v02.api.letsencrypt.org/directory) while testing —
production enforces strict rate limits that a misconfigured setup can
exhaust for a whole domain.

- default: `https://acme-v02.api.letsencrypt.org/directory`

### profile

`string`

ACME certificate profile, for CAs that offer them (e.g. Let's Encrypt
"classic", "tlsserver", "shortlived"). Leave empty for the CA default.

### preferredChain

`string`

Preferred certificate chain to request from the CA, matched against the
Common Name of the chain's root certificate (e.g. "ISRG Root X1").
Relevant when a CA offers multiple chains; the CA falls back to its
default chain when no match exists.

### caBundle

`string`

PEM bundle used to validate the ACME server's TLS certificate — for
private ACME CAs (e.g. an internal Smallstep/step-ca) whose certificate
is not in the system trust store. Mutually exclusive with skip_tls_verify.

### skipTlsVerify

`bool`

Disable TLS verification when talking to the ACME server. INSECURE —
only for lab environments; prefer ca_bundle for private CAs.

### externalAccountBinding

[`CertManagerAcmeExternalAccountBinding`](dev.planton.kubernetes.CertManagerAcmeExternalAccountBinding.md)

External Account Binding — required by CAs that tie ACME accounts to an
existing customer account (ZeroSSL, Google Trust Services, Sectigo).

Its fields are described once, on the [CertManagerAcmeExternalAccountBinding](dev.planton.kubernetes.CertManagerAcmeExternalAccountBinding.md) page.

### disableAccountKeyGeneration

`bool`

When true, cert-manager will NOT generate a new ACME account key and
instead requires the account key Secret to already exist. Used when
migrating an existing ACME account between clusters.

### enableDurationFeature

`bool`

When true, request the certificate validity period from the CA via the
ACME "notAfter" field (only where Certificate resources set a duration;
support varies by CA).

### solvers

[`[]CertManagerAcmeSolver`](dev.planton.kubernetes.CertManagerAcmeSolver.md) · required

Challenge solvers, tried in order of selector specificity. At least one
is required: an ACME issuer without solvers can never satisfy a
challenge, so every issuance would hang — cert-manager accepts such an
issuer but it is always a misconfiguration, rejected here instead.
A single catch-all solver (no selector) is the common case; add
selector-scoped solvers when different DNS zones need different
providers or when specific certificates must use HTTP-01.

Its fields are described once, on the [[]CertManagerAcmeSolver](dev.planton.kubernetes.CertManagerAcmeSolver.md) page.

- rule: {"repeated":{"minItems":"1"}}
- rule: Each solver must configure exactly one challenge type — 'http01' (proves control of a domain by serving a token over HTTP; requires public reachability on port 80) or 'dns01' (proves control by publishing a DNS TXT record; required for wildcard certificates)

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
