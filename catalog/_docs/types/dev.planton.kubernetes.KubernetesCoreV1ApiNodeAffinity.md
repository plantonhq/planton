# KubernetesCoreV1ApiNodeAffinity

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiNodeAffinity` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiNodeAffinity: Node affinity is a group of node affinity
scheduling rules.

Faithful to upstream core/v1 NodeAffinity.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `requiredDuringSchedulingIgnoredDuringExecution` | [`KubernetesCoreV1ApiNodeSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelector.md) |  |  |  |
| `preferredDuringSchedulingIgnoredDuringExecution` | [`[]KubernetesCoreV1ApiPreferredSchedulingTerm`](dev.planton.kubernetes.KubernetesCoreV1ApiPreferredSchedulingTerm.md) |  |  |  |

## Field Details

### requiredDuringSchedulingIgnoredDuringExecution

[`KubernetesCoreV1ApiNodeSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelector.md)

If the affinity requirements specified by this field are not met at
scheduling time, the pod will not be scheduled onto the node. If the
affinity requirements specified by this field cease to be met at some point
during pod execution (e.g. due to an update), the system may or may not try
to eventually evict the pod from its node.

Its fields are described once, on the [KubernetesCoreV1ApiNodeSelector](dev.planton.kubernetes.KubernetesCoreV1ApiNodeSelector.md) page.

### preferredDuringSchedulingIgnoredDuringExecution

[`[]KubernetesCoreV1ApiPreferredSchedulingTerm`](dev.planton.kubernetes.KubernetesCoreV1ApiPreferredSchedulingTerm.md)

The scheduler will prefer to schedule pods to nodes that satisfy the
affinity expressions specified by this field, but it may choose a node that
violates one or more of the expressions. The node that is most preferred is
the one with the greatest sum of weights, i.e. for each node that meets all
of the scheduling requirements (resource request, requiredDuringScheduling
affinity expressions, etc.), compute a sum by iterating through the
elements of this field and adding "weight" to the sum if the node matches
the corresponding matchExpressions; the node(s) with the highest sum are
the most preferred.

Its fields are described once, on the [[]KubernetesCoreV1ApiPreferredSchedulingTerm](dev.planton.kubernetes.KubernetesCoreV1ApiPreferredSchedulingTerm.md) page.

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
