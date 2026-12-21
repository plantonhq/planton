# KubernetesCoreV1ApiNodeSelectorRequirement

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiNodeSelectorRequirement: A node selector requirement is a
selector that contains values, a key, and an operator that relates the key
and values.

Faithful to upstream core/v1 NodeSelectorRequirement.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `key` | `string` | yes |  |  |
| `operator` | `string` |  |  |  |
| `values` | `[]string` |  |  |  |

## Field Details

### key

`string` · required

The label key that the selector applies to.

- rule: {"string":{"minLen":"1"}}

### operator

`string`

Represents a key's relationship to a set of values. Valid operators are In,
NotIn, Exists, DoesNotExist. Gt, and Lt.

- rule: {"string":{"in":["In","NotIn","Exists","DoesNotExist","Gt","Lt"]}}

### values

`[]string`

An array of string values. If the operator is In or NotIn, the values array
must be non-empty. If the operator is Exists or DoesNotExist, the values
array must be empty. If the operator is Gt or Lt, the values array must
have a single element, which will be interpreted as an integer. This array
is replaced during a strategic merge patch.

## Validation Rules

- `node_selector_requirement.values_by_operator`: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesAgentSubstrateWorkerPool
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesGoFeatureFlag
- KubernetesJob
- KubernetesLangfuse
- KubernetesMongodb
- KubernetesMongodbClusterSync
- KubernetesPerconaMongoOperator
- KubernetesStatefulSet
