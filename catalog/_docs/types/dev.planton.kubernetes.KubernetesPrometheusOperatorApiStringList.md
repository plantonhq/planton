# KubernetesPrometheusOperatorApiStringList

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiStringList` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiStringList is a list of strings: the values of
one URL query parameter. It exists because a proto map value cannot itself
be a list; the map field carries
(dev.planton.shared.options.kubernetes_list_valued_map), so the object
receives the bare list under the parameter's name.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `values` | `[]string` |  |  |  |

## Field Details

### values

`[]string`

The parameter's values, each sent as its own `name=value` pair.

## Used By

- KubernetesPodMonitor
- KubernetesServiceMonitor
