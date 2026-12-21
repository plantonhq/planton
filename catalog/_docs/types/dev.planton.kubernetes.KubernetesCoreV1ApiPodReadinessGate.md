# KubernetesCoreV1ApiPodReadinessGate

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPodReadinessGate` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPodReadinessGate contains the reference to a pod
condition.

Faithful to upstream core/v1 PodReadinessGate.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `conditionType` | `string` | yes |  |  |

## Field Details

### conditionType

`string` · required

`conditionType` refers to a condition in the pod's condition list with
matching type.

- rule: {"string":{"minLen":"1"}}

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
