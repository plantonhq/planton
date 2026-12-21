# CertManagerVaultConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerVaultConfig` -- described once here; every kind that holds it links to this page.

Vault issuer configuration: certificates signed by a Vault (or OpenBao)
PKI secrets engine.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `server` | `string` | yes |  |  |
| `path` | `string` | yes |  |  |
| `vaultNamespace` | `string` |  |  |  |
| `caBundle` | `string` |  |  |  |
| `serverName` | `string` |  |  |  |
| `tokenAuth` | [`CertManagerVaultTokenAuth`](dev.planton.kubernetes.CertManagerVaultTokenAuth.md) |  |  |  |
| `appRoleAuth` | [`CertManagerVaultAppRoleAuth`](dev.planton.kubernetes.CertManagerVaultAppRoleAuth.md) |  |  |  |
| `kubernetesAuth` | [`CertManagerVaultKubernetesAuth`](dev.planton.kubernetes.CertManagerVaultKubernetesAuth.md) |  |  |  |

## Field Details

### server

`string` · required

Vault server URL (e.g. "https://vault.example.com:8200").

- rule: {"required":true}

### path

`string` · required

PKI signing path (e.g. "pki_int/sign/example-dot-com").

- rule: {"required":true}

### vaultNamespace

`string`

Vault Enterprise namespace (empty for OSS Vault / OpenBao root).

### caBundle

`string`

PEM bundle to validate the Vault server's TLS certificate, for private
CAs. Empty = system trust store.

### serverName

`string`

SNI host name used when validating the Vault server certificate, when it
differs from the server URL host.

### tokenAuth

[`CertManagerVaultTokenAuth`](dev.planton.kubernetes.CertManagerVaultTokenAuth.md)

Static Vault token auth.

Its fields are described once, on the [CertManagerVaultTokenAuth](dev.planton.kubernetes.CertManagerVaultTokenAuth.md) page.

### appRoleAuth

[`CertManagerVaultAppRoleAuth`](dev.planton.kubernetes.CertManagerVaultAppRoleAuth.md)

AppRole auth.

Its fields are described once, on the [CertManagerVaultAppRoleAuth](dev.planton.kubernetes.CertManagerVaultAppRoleAuth.md) page.

### kubernetesAuth

[`CertManagerVaultKubernetesAuth`](dev.planton.kubernetes.CertManagerVaultKubernetesAuth.md)

Kubernetes auth method — Vault validates the cluster ServiceAccount
token; no static secret involved (the keyless path).

Its fields are described once, on the [CertManagerVaultKubernetesAuth](dev.planton.kubernetes.CertManagerVaultKubernetesAuth.md) page.

## Validation Rules

- `vault.auth_required`: Vault authentication is required — choose token (static Vault token), app_role (AppRole role_id + secret_id), or kubernetes (the cluster's ServiceAccount token via Vault's Kubernetes auth method, the keyless path)

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
