# KubernetesPrometheusOperatorApiSecretKeySelectorList

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelectorList` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiSecretKeySelectorList is a list of Secret keys:
the value of one proxy CONNECT header (a header may repeat). It exists
because a proto map value cannot itself be a list; the map field carries
(dev.planton.shared.options.kubernetes_list_valued_map), so the object
receives the bare list under the header's name.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `values` | [`[]KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) | yes |  |  |

## Field Details

### values

[`[]KubernetesPrometheusOperatorApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) · required

The Secret keys whose values are sent, one header line each. Upstream
refuses an empty list.

Its fields are described once, on the [[]KubernetesPrometheusOperatorApiSecretKeySelector](dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector.md) page.

- rule: {"repeated":{"minItems":"1"}}

## Used By

- KubernetesPodMonitor
- KubernetesServiceMonitor
