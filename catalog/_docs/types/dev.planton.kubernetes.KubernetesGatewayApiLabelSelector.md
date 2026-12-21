# KubernetesGatewayApiLabelSelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesGatewayApiLabelSelector` -- described once here; every kind that holds it links to this page.

KubernetesGatewayApiLabelSelector is a Kubernetes label selector used to
choose namespaces (mirrors metav1.LabelSelector). Reused for AllowedRoutes
and the Gateway's AllowedListeners namespace selection.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `matchLabels` | `map<string, string>` |  |  |  |
| `matchExpressions` | [`[]KubernetesGatewayApiLabelSelectorRequirement`](dev.planton.kubernetes.KubernetesGatewayApiLabelSelectorRequirement.md) |  |  |  |

## Field Details

### matchLabels

`map<string, string>`

Map of {key,value} pairs. A namespace matches if it carries all of these
labels.

### matchExpressions

[`[]KubernetesGatewayApiLabelSelectorRequirement`](dev.planton.kubernetes.KubernetesGatewayApiLabelSelectorRequirement.md)

List of label selector requirements, ANDed together with match_labels.

Its fields are described once, on the [[]KubernetesGatewayApiLabelSelectorRequirement](dev.planton.kubernetes.KubernetesGatewayApiLabelSelectorRequirement.md) page.

## Used By

- KubernetesGateway
- KubernetesListenerSet
