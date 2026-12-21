# KubernetesCoreV1ApiPodSchedulingGate

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPodSchedulingGate` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPodSchedulingGate is associated to a Pod to guard its
scheduling.

Faithful to upstream core/v1 PodSchedulingGate.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |

## Field Details

### name

`string` · required

`name` of the scheduling gate. Each scheduling gate must have a unique name
field.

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
