# KubernetesCoreV1ApiWeightedPodAffinityTerm

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiWeightedPodAffinityTerm` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiWeightedPodAffinityTerm: The weights of all of the matched
WeightedPodAffinityTerm fields are added per-node to find the most preferred
node(s)

Faithful to upstream core/v1 WeightedPodAffinityTerm.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `weight` | `int32` | yes |  |  |
| `podAffinityTerm` | [`KubernetesCoreV1ApiPodAffinityTerm`](dev.planton.kubernetes.KubernetesCoreV1ApiPodAffinityTerm.md) | yes |  |  |

## Field Details

### weight

`int32` · required · optional (explicit presence)

weight associated with matching the corresponding podAffinityTerm, in the
range 1-100.

- rule: {"required":true,"int32":{"lte":100,"gte":1}}

### podAffinityTerm

[`KubernetesCoreV1ApiPodAffinityTerm`](dev.planton.kubernetes.KubernetesCoreV1ApiPodAffinityTerm.md) · required

Required. A pod affinity term, associated with the corresponding weight.

Its fields are described once, on the [KubernetesCoreV1ApiPodAffinityTerm](dev.planton.kubernetes.KubernetesCoreV1ApiPodAffinityTerm.md) page.

- rule: {"required":true}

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
