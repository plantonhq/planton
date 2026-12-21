# KubernetesPrometheusOperatorApiTlsConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiTlsConfig` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiTlsConfig is the TLS client configuration of
a ServiceMonitor endpoint: everything SafeTLSConfig carries, plus files read
from the Prometheus container's own filesystem. Faithful to upstream
TLSConfig (SafeTLSConfig inlined, plus TLSFilesConfig).

Each part comes from one source: a CA from `ca` or `ca_file`, a client
certificate from `cert` or `cert_file`, its key from `key_secret` or
`key_file`. A client certificate always comes with its key.

The file fields name paths inside the Prometheus pod, which only work when
that pod mounts them (the service-account token at
/var/run/secrets/kubernetes.io/serviceaccount/ca.crt is the common case).
A Prometheus whose `arbitraryFSAccessThroughSMs.deny` is set refuses every
ServiceMonitor that names a file, so prefer the Secret and ConfigMap forms.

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
| `caFile` | `string` |  |  |  |
| `certFile` | `string` |  |  |  |
| `keyFile` | `string` |  |  |  |

## Field Details

### ca

[`KubernetesPrometheusOperatorApiSecretOrConfigMap`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretOrConfigMap.md)

The certificate authority used to verify the target's certificate, from a
Secret or ConfigMap. Excludes ca_file.

Its fields are described once, on the [KubernetesPrometheusOperatorApiSecretOrConfigMap](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretOrConfigMap.md) page.

- rule: Take the value from a Secret or from a ConfigMap, not both

### cert

[`KubernetesPrometheusOperatorApiSecretOrConfigMap`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretOrConfigMap.md)

The client certificate presented for mutual TLS, from a Secret or
ConfigMap. Requires a key (key_secret or key_file); excludes cert_file.

Its fields are described once, on the [KubernetesPrometheusOperatorApiSecretOrConfigMap](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretOrConfigMap.md) page.

- rule: Take the value from a Secret or from a ConfigMap, not both

### keySecret

[`KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md)

The Secret key holding the client certificate's private key. Requires a
certificate (cert or cert_file); excludes key_file.

Its fields are described once, on the [KubernetesPrometheusOperatorApiSecretKeySelector](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) page.

### serverName

`string` · optional (explicit presence)

The hostname the target's certificate must carry, when it differs from
the address Prometheus dials.

### insecureSkipVerify

`bool` · optional (explicit presence)

Skips verification of the target's certificate. Prefer a CA.

### minVersion

`string` · optional (explicit presence)

The minimum TLS version accepted: "TLS10", "TLS11", "TLS12" or "TLS13".
Requires Prometheus >= 2.35.

- rule: {"string":{"in":["TLS10","TLS11","TLS12","TLS13"]}}

### maxVersion

`string` · optional (explicit presence)

The maximum TLS version accepted, at least min_version. Requires
Prometheus >= 2.41.

- rule: {"string":{"in":["TLS10","TLS11","TLS12","TLS13"]}}

### caFile

`string`

Path of a CA certificate file inside the Prometheus container. Excludes
ca. The in-cluster API server's CA is
/var/run/secrets/kubernetes.io/serviceaccount/ca.crt.

### certFile

`string`

Path of a client certificate file inside the Prometheus container.
Requires a key; excludes cert.

### keyFile

`string`

Path of the client certificate's private key file inside the Prometheus
container. Requires a certificate; excludes key_secret.

## Validation Rules

- `tls_config.one_ca_source`: Take the CA from ca or from ca_file, not both
- `tls_config.one_cert_source`: Take the client certificate from cert or from cert_file, not both
- `tls_config.one_key_source`: Take the client key from key_secret or from key_file, not both
- `tls_config.cert_with_key`: A client certificate (cert or cert_file) and its private key (key_secret or key_file) are set together or not at all
- `tls_config.version_order`: max_version must be at least min_version

## Used By

- KubernetesServiceMonitor
