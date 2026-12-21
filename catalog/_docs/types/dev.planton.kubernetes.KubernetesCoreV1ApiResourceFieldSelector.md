# KubernetesCoreV1ApiResourceFieldSelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiResourceFieldSelector` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiResourceFieldSelector represents container resources (cpu,
memory) and their output format.

Faithful to upstream core/v1 ResourceFieldSelector.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `containerName` | `string` |  |  |  |
| `resource` | `string` | yes |  |  |
| `divisor` | `string` |  |  |  |

## Field Details

### containerName

`string`

Container name: required for volumes, optional for env vars.

### resource

`string` · required

Required: resource to select.

- rule: {"string":{"minLen":"1"}}

### divisor

`string` · optional (explicit presence)

Specifies the output format of the exposed resources, defaults to "1"

- rule: {"string":{"pattern":"^(\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))(([KMGTPE]i)|[numkMGTPE]|([eE](\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))))?$"}}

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
