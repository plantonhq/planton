# KubernetesCoreV1ApiContainerRestartRule

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiContainerRestartRule` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiContainerRestartRule describes how a container exit is
handled.

Faithful to upstream core/v1 ContainerRestartRule.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `action` | `string` |  |  |  |
| `exitCodes` | [`KubernetesCoreV1ApiContainerRestartRuleOnExitCodes`](dev.planton.kubernetes.KubernetesCoreV1ApiContainerRestartRuleOnExitCodes.md) |  |  |  |

## Field Details

### action

`string`

Specifies the action taken on a container exit if the requirements are
satisfied. The only possible value is "Restart" to restart the container.

- rule: {"string":{"in":["Restart","RestartAllContainers"]}}

### exitCodes

[`KubernetesCoreV1ApiContainerRestartRuleOnExitCodes`](dev.planton.kubernetes.KubernetesCoreV1ApiContainerRestartRuleOnExitCodes.md)

Represents the exit codes to check on container exits.

Its fields are described once, on the [KubernetesCoreV1ApiContainerRestartRuleOnExitCodes](dev.planton.kubernetes.KubernetesCoreV1ApiContainerRestartRuleOnExitCodes.md) page.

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
