# KubernetesCoreV1ApiPodAntiAffinity

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPodAntiAffinity` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPodAntiAffinity: Pod anti affinity is a group of inter pod
anti affinity scheduling rules.

Faithful to upstream core/v1 PodAntiAffinity.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `requiredDuringSchedulingIgnoredDuringExecution` | [`[]KubernetesCoreV1ApiPodAffinityTerm`](dev.planton.kubernetes.KubernetesCoreV1ApiPodAffinityTerm.md) |  |  |  |
| `preferredDuringSchedulingIgnoredDuringExecution` | [`[]KubernetesCoreV1ApiWeightedPodAffinityTerm`](dev.planton.kubernetes.KubernetesCoreV1ApiWeightedPodAffinityTerm.md) |  |  |  |

## Field Details

### requiredDuringSchedulingIgnoredDuringExecution

[`[]KubernetesCoreV1ApiPodAffinityTerm`](dev.planton.kubernetes.KubernetesCoreV1ApiPodAffinityTerm.md)

If the anti-affinity requirements specified by this field are not met at
scheduling time, the pod will not be scheduled onto the node. If the
anti-affinity requirements specified by this field cease to be met at some
point during pod execution (e.g. due to a pod label update), the system may
or may not try to eventually evict the pod from its node. When there are
multiple elements, the lists of nodes corresponding to each podAffinityTerm
are intersected, i.e. all terms must be satisfied.

Its fields are described once, on the [[]KubernetesCoreV1ApiPodAffinityTerm](dev.planton.kubernetes.KubernetesCoreV1ApiPodAffinityTerm.md) page.

### preferredDuringSchedulingIgnoredDuringExecution

[`[]KubernetesCoreV1ApiWeightedPodAffinityTerm`](dev.planton.kubernetes.KubernetesCoreV1ApiWeightedPodAffinityTerm.md)

The scheduler will prefer to schedule pods to nodes that satisfy the
anti-affinity expressions specified by this field, but it may choose a node
that violates one or more of the expressions. The node that is most
preferred is the one with the greatest sum of weights, i.e. for each node
that meets all of the scheduling requirements (resource request,
requiredDuringScheduling anti-affinity expressions, etc.), compute a sum by
iterating through the elements of this field and subtracting "weight" from
the sum if the node has pods which matches the corresponding
podAffinityTerm; the node(s) with the highest sum are the most preferred.

Its fields are described once, on the [[]KubernetesCoreV1ApiWeightedPodAffinityTerm](dev.planton.kubernetes.KubernetesCoreV1ApiWeightedPodAffinityTerm.md) page.

## Used By

- KubernetesAgentSandbox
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
- KubernetesPerconaMongoOperator
- KubernetesStatefulSet
