# KubernetesPrometheusOperatorApiOAuth2

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiOAuth2` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiOAuth2 makes Prometheus fetch an access token
with the OAuth2 client-credentials grant and send it as a bearer token on
every scrape. Faithful to upstream OAuth2 (ProxyConfig inlined). Requires
Prometheus >= 2.27.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `clientId` | [`KubernetesPrometheusOperatorApiSecretOrConfigMap`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretOrConfigMap.md) | yes |  |  |
| `clientSecret` | [`KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) | yes |  |  |
| `tokenUrl` | `string` | yes |  |  |
| `scopes` | `[]string` |  |  |  |
| `endpointParams` | `map<string, string>` |  |  |  |
| `tlsConfig` | [`KubernetesPrometheusOperatorApiSafeTlsConfig`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSafeTlsConfig.md) |  |  |  |
| `proxyUrl` | `string` |  |  |  |
| `noProxy` | `string` |  |  |  |
| `proxyFromEnvironment` | `bool` |  |  |  |
| `proxyConnectHeader` | [`map<string, KubernetesPrometheusOperatorApiSecretKeySelectorList>`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelectorList.md) |  |  |  |

## Field Details

### clientId

[`KubernetesPrometheusOperatorApiSecretOrConfigMap`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretOrConfigMap.md) · required

The OAuth2 client's id, from a Secret or (as it is not secret) a
ConfigMap.

Its fields are described once, on the [KubernetesPrometheusOperatorApiSecretOrConfigMap](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretOrConfigMap.md) page.

- rule: {"required":true}
- rule: Take the value from a Secret or from a ConfigMap, not both

### clientSecret

[`KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) · required

The Secret key holding the OAuth2 client's secret.

Its fields are described once, on the [KubernetesPrometheusOperatorApiSecretKeySelector](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) page.

- rule: {"required":true}

### tokenUrl

`string` · required

The token endpoint, "https://<issuer>/oauth2/token".

- rule: {"string":{"minLen":"1","pattern":"^(http|https)://.+$"}}

### scopes

`[]string`

The scopes requested with the token.

### endpointParams

`map<string, string>`

Extra form parameters sent to the token endpoint (an `audience`, a
`resource`).

### tlsConfig

[`KubernetesPrometheusOperatorApiSafeTlsConfig`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSafeTlsConfig.md)

TLS for the connection to the token endpoint (not to the target).
Requires Prometheus >= 2.43.

Its fields are described once, on the [KubernetesPrometheusOperatorApiSafeTlsConfig](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSafeTlsConfig.md) page.

- rule: A client certificate (cert) and its private key (key_secret) are set together or not at all
- rule: max_version must be at least min_version

### proxyUrl

`string` · optional (explicit presence)

The proxy that token requests go through, "http://", "https://" or
"socks5://". Excludes proxy_from_environment. Requires Prometheus >= 2.43.

- rule: {"string":{"pattern":"^(http|https|socks5)://.+$"}}

### noProxy

`string` · optional (explicit presence)

Comma-separated hosts, domains, IPs or CIDRs (ports allowed) that bypass
proxy_url. Requires proxy_url. Requires Prometheus >= 2.43.

### proxyFromEnvironment

`bool` · optional (explicit presence)

Take the proxy from the Prometheus container's HTTP_PROXY, HTTPS_PROXY and
NO_PROXY environment variables. Excludes proxy_url and no_proxy. Requires
Prometheus >= 2.43.

### proxyConnectHeader

[`map<string, KubernetesPrometheusOperatorApiSecretKeySelectorList>`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelectorList.md)

Headers sent to the proxy on CONNECT, each value read from Secret keys
(a header may repeat): `{Proxy-Authorization: {values: [{name: ...,
key: ...}]}}` in the manifest, `{Proxy-Authorization: [...]}` on the
object. Requires proxy_url or proxy_from_environment. Requires Prometheus
>= 2.43.

Its fields are described once, on the [map<string, KubernetesPrometheusOperatorApiSecretKeySelectorList>](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelectorList.md) page.

## Validation Rules

- `oauth2.client_id_source`: client_id takes its value from a Secret or a ConfigMap
- `oauth2.proxy_connect_header_needs_proxy`: proxy_connect_header needs proxy_url or proxy_from_environment
- `oauth2.proxy_from_environment_alone`: proxy_from_environment takes the proxy from the environment, so proxy_url and no_proxy must be unset
- `oauth2.no_proxy_needs_proxy_url`: no_proxy needs proxy_url

## Used By

- KubernetesPodMonitor
- KubernetesServiceMonitor
