# KubernetesCoreV1ApiSELinuxOptions

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiSELinuxOptions` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiSELinuxOptions are the labels to be applied to the
container.

Faithful to upstream core/v1 SELinuxOptions.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `user` | `string` |  |  |  |
| `role` | `string` |  |  |  |
| `type` | `string` |  |  |  |
| `level` | `string` |  |  |  |

## Field Details

### user

`string`

`user` is a SELinux user label that applies to the container.

### role

`string`

`role` is a SELinux role label that applies to the container.

### type

`string`

`type` is a SELinux type label that applies to the container.

### level

`string`

`level` is SELinux level label that applies to the container.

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
