# KubernetesCoreV1ApiExecAction

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiExecAction` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiExecAction describes a "run in container" action.

Faithful to upstream core/v1 ExecAction.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `command` | `[]string` |  |  |  |

## Field Details

### command

`[]string`

`command` is the command line to execute inside the container, the working
directory for the command  is root ('/') in the container's filesystem. The
command is simply exec'd, it is not run inside a shell, so traditional
shell instructions ('|', etc) won't work. To use a shell, you need to
explicitly call out to that shell. Exit status of 0 is treated as
live/healthy and non-zero is unhealthy.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesMongodb
- KubernetesMongodbClusterSync
- KubernetesStatefulSet
