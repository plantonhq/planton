# KubernetesPrometheusOperatorApiSecretOrConfigMap

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretOrConfigMap` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiSecretOrConfigMap takes a value from either a
Secret or a ConfigMap, never both. Faithful to upstream SecretOrConfigMap.
Use the Secret form for anything private and the ConfigMap form for public
material such as a CA bundle.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `secret` | [`KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) |  |  |  |
| `configMap` | [`KubernetesPrometheusOperatorApiConfigMapKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiConfigMapKeySelector.md) |  |  |  |

## Field Details

### secret

[`KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md)

The Secret key holding the value.

Its fields are described once, on the [KubernetesPrometheusOperatorApiSecretKeySelector](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) page.

### configMap

[`KubernetesPrometheusOperatorApiConfigMapKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiConfigMapKeySelector.md)

The ConfigMap key holding the value.

Its fields are described once, on the [KubernetesPrometheusOperatorApiConfigMapKeySelector](dev.planton.kubernetes.KubernetesPrometheusOperatorApiConfigMapKeySelector.md) page.

## Validation Rules

- `secret_or_config_map.one_source`: Take the value from a Secret or from a ConfigMap, not both

## Used By

- KubernetesPodMonitor
- KubernetesServiceMonitor
