# KubernetesCoreV1ApiSleepAction

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiSleepAction` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiSleepAction describes a "sleep" action.

Faithful to upstream core/v1 SleepAction.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `seconds` | `int64` | yes |  |  |

## Field Details

### seconds

`int64` · required · optional (explicit presence)

`seconds` is the number of seconds to sleep.

- rule: {"required":true}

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
