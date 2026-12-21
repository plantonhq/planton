# KubernetesCoreV1ApiPreferredSchedulingTerm

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPreferredSchedulingTerm` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPreferredSchedulingTerm: An empty preferred scheduling
term matches all objects with implicit weight 0 (i.e. it's a no-op). A null
preferred scheduling term matches no objects (i.e. is also a no-op).

Faithful to upstream core/v1 PreferredSchedulingTerm.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `weight` | `int32` | yes |  |  |
| `preference` | [`KubernetesCoreV1ApiNodeSelectorTerm`](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelectorTerm.md) | yes |  |  |

## Field Details

### weight

`int32` · required · optional (explicit presence)

`weight` associated with matching the corresponding nodeSelectorTerm, in
the range 1-100.

- rule: {"required":true,"int32":{"lte":100,"gte":1}}

### preference

[`KubernetesCoreV1ApiNodeSelectorTerm`](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelectorTerm.md) · required

A node selector term, associated with the corresponding weight.

Its fields are described once, on the [KubernetesCoreV1ApiNodeSelectorTerm](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelectorTerm.md) page.

- rule: {"required":true}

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
