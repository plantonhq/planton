# KubernetesCoreV1ApiCapabilities

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiCapabilities` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiCapabilities: Adds and removes POSIX capabilities from
running containers.

Faithful to upstream core/v1 Capabilities.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `add` | `[]string` |  |  |  |
| `drop` | `[]string` |  |  |  |

## Field Details

### add

`[]string`

Added capabilities.

### drop

`[]string`

Removed capabilities.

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
