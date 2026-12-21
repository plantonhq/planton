# KubernetesCoreV1ApiContainerRestartRuleOnExitCodes

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiContainerRestartRuleOnExitCodes` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiContainerRestartRuleOnExitCodes describes the condition
for handling an exited container based on its exit codes.

Faithful to upstream core/v1 ContainerRestartRuleOnExitCodes.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `operator` | `string` |  |  |  |
| `values` | `[]int32` |  |  |  |

## Field Details

### operator

`string`

Represents the relationship between the container exit code(s) and the
specified values. Possible values are: - In: the requirement is satisfied
if the container exit code is in the set of specified values. - NotIn: the
requirement is satisfied if the container exit code is not in the set of
specified values.

- rule: {"string":{"in":["In","NotIn"]}}

### values

`[]int32`

Specifies the set of values to check for container exit codes. At most 255
elements are allowed.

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
