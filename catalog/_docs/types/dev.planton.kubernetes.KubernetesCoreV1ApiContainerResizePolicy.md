# KubernetesCoreV1ApiContainerResizePolicy

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiContainerResizePolicy` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiContainerResizePolicy represents resource resize policy
for the container.

Faithful to upstream core/v1 ContainerResizePolicy.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `resourceName` | `string` | yes |  |  |
| `restartPolicy` | `string` |  |  |  |

## Field Details

### resourceName

`string` · required

Name of the resource to which this resource resize policy applies.
Supported values: cpu, memory.

- rule: {"string":{"minLen":"1"}}

### restartPolicy

`string`

Restart policy to apply when specified resource is resized. If not
specified, it defaults to NotRequired.

- rule: {"string":{"in":["NotRequired","RestartContainer"]}}

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesMongodb
- KubernetesStatefulSet
