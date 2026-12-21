# KubernetesCoreV1ApiLabelSelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiLabelSelector: Note: There are two different styles of
label selectors used in versioned types: an older style which is represented
as just a string in versioned types, and a newer style that is structured.
LabelSelector is an internal representation for the latter style. A label
selector is a label query over a set of resources. The result of matchLabels
and matchExpressions are ANDed. An empty label selector matches all objects.
A null label selector matches no objects.

Faithful to upstream apimachinery meta/v1 LabelSelector.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `matchLabels` | `map<string, string>` |  |  |  |
| `matchExpressions` | [`[]KubernetesCoreV1ApiLabelSelectorRequirement`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelectorRequirement.md) |  |  |  |

## Field Details

### matchLabels

`map<string, string>`

matchLabels is a map of {key,value} pairs. A single {key,value} in the
matchLabels map is equivalent to an element of matchExpressions, whose key
field is "key", the operator is "In", and the values array contains only
"value". The requirements are ANDed.

### matchExpressions

[`[]KubernetesCoreV1ApiLabelSelectorRequirement`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelectorRequirement.md)

matchExpressions is a list of label selector requirements. The requirements
are ANDed.

Its fields are described once, on the [[]KubernetesCoreV1ApiLabelSelectorRequirement](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelectorRequirement.md) page.

- rule: In and NotIn need at least one value; Exists and DoesNotExist take none

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxClaim
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesGoFeatureFlag
- KubernetesJob
- KubernetesLangfuse
- KubernetesMongodb
- KubernetesMongodbClusterSync
- KubernetesOtelCollector
- KubernetesPerconaMongoOperator
- KubernetesStatefulSet
