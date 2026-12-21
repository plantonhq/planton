# KubernetesPrometheusOperatorApiBasicAuth

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiBasicAuth` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiBasicAuth sends HTTP Basic authentication,
each half read from a Secret key. Faithful to upstream BasicAuth.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `username` | [`KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) |  |  |  |
| `password` | [`KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) |  |  |  |

## Field Details

### username

[`KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md)

The Secret key holding the username.

Its fields are described once, on the [KubernetesPrometheusOperatorApiSecretKeySelector](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) page.

### password

[`KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md)

The Secret key holding the password.

Its fields are described once, on the [KubernetesPrometheusOperatorApiSecretKeySelector](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) page.

## Used By

- KubernetesPodMonitor
- KubernetesServiceMonitor
