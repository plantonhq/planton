# KubernetesPrometheusOperatorApiSafeTlsConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiSafeTlsConfig` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiSafeTlsConfig is the TLS client
configuration whose material comes only from Secrets and ConfigMaps.
Faithful to upstream SafeTLSConfig (a PodMonitor endpoint's tlsConfig, and
every OAuth2 token request's).

A client certificate and its key come together: the operator skips a
monitor that sets one without the other.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `ca` | [`KubernetesPrometheusOperatorApiSecretOrConfigMap`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretOrConfigMap.md) |  |  |  |
| `cert` | [`KubernetesPrometheusOperatorApiSecretOrConfigMap`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretOrConfigMap.md) |  |  |  |
| `keySecret` | [`KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) |  |  |  |
| `serverName` | `string` |  |  |  |
| `insecureSkipVerify` | `bool` |  |  |  |
| `minVersion` | `string` |  |  |  |
| `maxVersion` | `string` |  |  |  |

## Field Details

### ca

[`KubernetesPrometheusOperatorApiSecretOrConfigMap`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretOrConfigMap.md)

The certificate authority used to verify the target's certificate. Unset,
Prometheus trusts its container's system roots, which a cluster-internal
CA is not among.

Its fields are described once, on the [KubernetesPrometheusOperatorApiSecretOrConfigMap](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretOrConfigMap.md) page.

- rule: Take the value from a Secret or from a ConfigMap, not both

### cert

[`KubernetesPrometheusOperatorApiSecretOrConfigMap`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretOrConfigMap.md)

The client certificate presented for mutual TLS. Requires key_secret.

Its fields are described once, on the [KubernetesPrometheusOperatorApiSecretOrConfigMap](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretOrConfigMap.md) page.

- rule: Take the value from a Secret or from a ConfigMap, not both

### keySecret

[`KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md)

The Secret key holding the client certificate's private key. Requires
cert.

Its fields are described once, on the [KubernetesPrometheusOperatorApiSecretKeySelector](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) page.

### serverName

`string` · optional (explicit presence)

The hostname the target's certificate must carry, when it differs from
the address Prometheus dials (a pod IP never matches a certificate's
names).

### insecureSkipVerify

`bool` · optional (explicit presence)

Skips verification of the target's certificate. The connection is still
encrypted, but anyone on the path can impersonate the target; prefer `ca`
with the issuing CA.

### minVersion

`string` · optional (explicit presence)

The minimum TLS version accepted: "TLS10", "TLS11", "TLS12" or "TLS13".
Requires Prometheus >= 2.35.

- rule: {"string":{"in":["TLS10","TLS11","TLS12","TLS13"]}}

### maxVersion

`string` · optional (explicit presence)

The maximum TLS version accepted, at least min_version: "TLS10",
"TLS11", "TLS12" or "TLS13". Requires Prometheus >= 2.41.

- rule: {"string":{"in":["TLS10","TLS11","TLS12","TLS13"]}}

## Validation Rules

- `safe_tls_config.cert_with_key`: A client certificate (cert) and its private key (key_secret) are set together or not at all
- `safe_tls_config.version_order`: max_version must be at least min_version

## Used By

- KubernetesPodMonitor
- KubernetesServiceMonitor
