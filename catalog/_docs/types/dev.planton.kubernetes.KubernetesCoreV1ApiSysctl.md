# KubernetesCoreV1ApiSysctl

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiSysctl` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiSysctl defines a kernel parameter to be set.

Faithful to upstream core/v1 Sysctl.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `value` | `string` | yes |  |  |

## Field Details

### name

`string` · required

`name` of a property to set.

- rule: {"string":{"minLen":"1"}}

### value

`string` · required

`value` of a property to set.

- rule: {"string":{"minLen":"1"}}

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
- KubernetesOtelCollector
- KubernetesPerconaMongoOperator
- KubernetesStatefulSet
