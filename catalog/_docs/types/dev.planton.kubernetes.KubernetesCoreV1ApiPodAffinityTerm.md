# KubernetesCoreV1ApiPodAffinityTerm

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPodAffinityTerm` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPodAffinityTerm: Defines a set of pods (namely those
matching the labelSelector relative to the given namespace(s)) that this pod
should be co-located (affinity) or not co-located (anti-affinity) with, where
co-located is defined as running on a node whose value of the label with key
<topologyKey> matches that of any node on which a pod of the set of pods is
running.

Faithful to upstream core/v1 PodAffinityTerm.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `labelSelector` | [`KubernetesCoreV1ApiLabelSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md) |  |  |  |
| `namespaces` | `[]string` |  |  |  |
| `topologyKey` | `string` | yes |  |  |
| `namespaceSelector` | [`KubernetesCoreV1ApiLabelSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md) |  |  |  |
| `matchLabelKeys` | `[]string` |  |  |  |
| `mismatchLabelKeys` | `[]string` |  |  |  |

## Field Details

### labelSelector

[`KubernetesCoreV1ApiLabelSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md)

A label query over a set of resources, in this case pods. If it's null,
this PodAffinityTerm matches with no Pods.

Its fields are described once, on the [KubernetesCoreV1ApiLabelSelector](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md) page.

### namespaces

`[]string`

namespaces specifies a static list of namespace names that the term applies
to. The term is applied to the union of the namespaces listed in this field
and the ones selected by namespaceSelector. null or empty namespaces list
and null namespaceSelector means "this pod's namespace".

### topologyKey

`string` · required

This pod should be co-located (affinity) or not co-located (anti-affinity)
with the pods matching the labelSelector in the specified namespaces, where
co-located is defined as running on a node whose value of the label with
key topologyKey matches that of any node on which any of the selected pods
is running. Empty topologyKey is not allowed.

- rule: {"string":{"minLen":"1"}}

### namespaceSelector

[`KubernetesCoreV1ApiLabelSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md)

A label query over the set of namespaces that the term applies to. The term
is applied to the union of the namespaces selected by this field and the
ones listed in the namespaces field. null selector and null or empty
namespaces list means "this pod's namespace". An empty selector ({})
matches all namespaces.

Its fields are described once, on the [KubernetesCoreV1ApiLabelSelector](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md) page.

### matchLabelKeys

`[]string`

`matchLabelKeys` is a set of pod label keys to select which pods will be
taken into consideration. The keys are used to lookup values from the
incoming pod labels, those key-value labels are merged with `labelSelector`
as `key in (value)` to select the group of existing pods which pods will be
taken into consideration for the incoming pod's pod (anti) affinity. Keys
that don't exist in the incoming pod labels will be ignored. The default
value is empty. The same key is forbidden to exist in both matchLabelKeys
and labelSelector. Also, matchLabelKeys cannot be set when labelSelector
isn't set.

### mismatchLabelKeys

`[]string`

`mismatchLabelKeys` is a set of pod label keys to select which pods will be
taken into consideration. The keys are used to lookup values from the
incoming pod labels, those key-value labels are merged with `labelSelector`
as `key notin (value)` to select the group of existing pods which pods will
be taken into consideration for the incoming pod's pod (anti) affinity.
Keys that don't exist in the incoming pod labels will be ignored. The
default value is empty. The same key is forbidden to exist in both
mismatchLabelKeys and labelSelector. Also, mismatchLabelKeys cannot be set
when labelSelector isn't set.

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
