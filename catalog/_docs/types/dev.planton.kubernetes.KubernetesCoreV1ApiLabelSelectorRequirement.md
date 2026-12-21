# KubernetesCoreV1ApiLabelSelectorRequirement

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelectorRequirement` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiLabelSelectorRequirement: A label selector requirement is
a selector that contains values, a key, and an operator that relates the key
and values.

Faithful to upstream apimachinery meta/v1 LabelSelectorRequirement.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `key` | `string` | yes |  |  |
| `operator` | `string` | yes |  |  |
| `values` | `[]string` |  |  |  |

## Field Details

### key

`string` · required

key is the label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### operator

`string` · required

operator represents a key's relationship to a set of values. Valid
operators are In, NotIn, Exists and DoesNotExist.

- rule: {"string":{"minLen":"1"}}

### values

`[]string`

values is an array of string values. If the operator is In or NotIn, the
values array must be non-empty. If the operator is Exists or DoesNotExist,
the values array must be empty. This array is replaced during a strategic
merge patch.

## Validation Rules

- `label_selector_requirement.values_by_operator`: In and NotIn need at least one value; Exists and DoesNotExist take none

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
