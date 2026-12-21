# KubernetesPrometheusOperatorApiSafeAuthorization

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiSafeAuthorization` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiSafeAuthorization sets the Authorization
header Prometheus sends with every scrape: `<type> <credentials>`. Faithful
to upstream SafeAuthorization. The recommended way to send a bearer token
(it replaces the deprecated bearer_token_secret).

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `type` | `string` |  |  |  |
| `credentials` | [`KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) | yes |  |  |

## Field Details

### type

`string` · optional (explicit presence)

The authentication scheme written before the credentials,
case-insensitive. Unset, Prometheus sends "Bearer". "Basic" is refused
upstream: use basic_auth instead.

- rule: Basic authentication is basic_auth, not an authorization type

### credentials

[`KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) · required

The Secret key holding the credentials (the token itself). Required: the
operator skips a monitor whose authorization has none.

Its fields are described once, on the [KubernetesPrometheusOperatorApiSecretKeySelector](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) page.

- rule: {"required":true}

## Used By

- KubernetesPodMonitor
- KubernetesServiceMonitor
