# KubernetesCoreV1ApiNodeSelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelector` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiNodeSelector: A node selector represents the union of the
results of one or more label queries over a set of nodes; that is, it
represents the OR of the selectors represented by the node selector terms.

Faithful to upstream core/v1 NodeSelector.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `nodeSelectorTerms` | [`[]KubernetesCoreV1ApiNodeSelectorTerm`](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelectorTerm.md) | yes |  |  |

## Field Details

### nodeSelectorTerms

[`[]KubernetesCoreV1ApiNodeSelectorTerm`](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelectorTerm.md) · required

Required. A list of node selector terms. The terms are ORed.

Its fields are described once, on the [[]KubernetesCoreV1ApiNodeSelectorTerm](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelectorTerm.md) page.

- rule: {"repeated":{"minItems":"1"}}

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
