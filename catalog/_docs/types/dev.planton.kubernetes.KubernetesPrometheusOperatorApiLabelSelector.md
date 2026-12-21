# KubernetesPrometheusOperatorApiLabelSelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiLabelSelector` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiLabelSelector selects Kubernetes objects by
their labels. Faithful to upstream apimachinery LabelSelector. An empty
selector (`{}`) selects every object of the type in the searched
namespaces; all requirements are ANDed.

Infra-chart composability: the selected Services or pods are not a typed
cross-resource reference; Prometheus matches them by label at discovery
time, so no dependency edge is created. Match a workload's labels as the
workload kind sets them.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `matchLabels` | `map<string, string>` |  |  |  |
| `matchExpressions` | [`[]KubernetesPrometheusOperatorApiLabelSelectorRequirement`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiLabelSelectorRequirement.md) |  |  |  |

## Field Details

### matchLabels

`map<string, string>`

Labels an object must carry with exactly these values.

### matchExpressions

[`[]KubernetesPrometheusOperatorApiLabelSelectorRequirement`](dev.planton.kubernetes.KubernetesPrometheusOperatorApiLabelSelectorRequirement.md)

Set-based requirements on an object's labels.

Its fields are described once, on the [[]KubernetesPrometheusOperatorApiLabelSelectorRequirement](dev.planton.kubernetes.KubernetesPrometheusOperatorApiLabelSelectorRequirement.md) page.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

## Used By

- KubernetesPodMonitor
- KubernetesServiceMonitor
