# KubernetesCoreV1ApiNodeSelectorTerm

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelectorTerm` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiNodeSelectorTerm: A null or empty node selector term
matches no objects. The requirements of them are ANDed. The
TopologySelectorTerm type implements a subset of the NodeSelectorTerm.

Faithful to upstream core/v1 NodeSelectorTerm.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `matchExpressions` | [`[]KubernetesCoreV1ApiNodeSelectorRequirement`](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement.md) |  |  |  |
| `matchFields` | [`[]KubernetesCoreV1ApiNodeSelectorRequirement`](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement.md) |  |  |  |

## Field Details

### matchExpressions

[`[]KubernetesCoreV1ApiNodeSelectorRequirement`](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement.md)

A list of node selector requirements by node's labels.

Its fields are described once, on the [[]KubernetesCoreV1ApiNodeSelectorRequirement](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement.md) page.

- rule: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

### matchFields

[`[]KubernetesCoreV1ApiNodeSelectorRequirement`](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement.md)

A list of node selector requirements by node's fields.

Its fields are described once, on the [[]KubernetesCoreV1ApiNodeSelectorRequirement](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement.md) page.

- rule: In and NotIn need at least one value, Gt and Lt exactly one integer, and Exists and DoesNotExist none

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
