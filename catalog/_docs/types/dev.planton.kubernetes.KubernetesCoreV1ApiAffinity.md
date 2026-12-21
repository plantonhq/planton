# KubernetesCoreV1ApiAffinity

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiAffinity` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiAffinity is a group of affinity scheduling rules.

Faithful to upstream core/v1 Affinity.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `nodeAffinity` | [`KubernetesCoreV1ApiNodeAffinity`](dev.planton.kubernetes.KubernetesCoreV1ApiNodeAffinity.md) |  |  |  |
| `podAffinity` | [`KubernetesCoreV1ApiPodAffinity`](dev.planton.kubernetes.KubernetesCoreV1ApiPodAffinity.md) |  |  |  |
| `podAntiAffinity` | [`KubernetesCoreV1ApiPodAntiAffinity`](dev.planton.kubernetes.KubernetesCoreV1ApiPodAntiAffinity.md) |  |  |  |

## Field Details

### nodeAffinity

[`KubernetesCoreV1ApiNodeAffinity`](dev.planton.kubernetes.KubernetesCoreV1ApiNodeAffinity.md)

Describes node affinity scheduling rules for the pod.

Its fields are described once, on the [KubernetesCoreV1ApiNodeAffinity](dev.planton.kubernetes.KubernetesCoreV1ApiNodeAffinity.md) page.

### podAffinity

[`KubernetesCoreV1ApiPodAffinity`](dev.planton.kubernetes.KubernetesCoreV1ApiPodAffinity.md)

Describes pod affinity scheduling rules (e.g. co-locate this pod in the
same node, zone, etc. as some other pod(s)).

Its fields are described once, on the [KubernetesCoreV1ApiPodAffinity](dev.planton.kubernetes.KubernetesCoreV1ApiPodAffinity.md) page.

### podAntiAffinity

[`KubernetesCoreV1ApiPodAntiAffinity`](dev.planton.kubernetes.KubernetesCoreV1ApiPodAntiAffinity.md)

Describes pod anti-affinity scheduling rules (e.g. avoid putting this pod
in the same node, zone, etc. as some other pod(s)).

Its fields are described once, on the [KubernetesCoreV1ApiPodAntiAffinity](dev.planton.kubernetes.KubernetesCoreV1ApiPodAntiAffinity.md) page.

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
