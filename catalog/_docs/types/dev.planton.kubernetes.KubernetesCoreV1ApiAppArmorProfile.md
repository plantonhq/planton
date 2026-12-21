# KubernetesCoreV1ApiAppArmorProfile

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiAppArmorProfile` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiAppArmorProfile defines a pod or container's AppArmor
settings.

Faithful to upstream core/v1 AppArmorProfile.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `type` | `string` |  |  |  |
| `localhostProfile` | `string` |  |  |  |

## Field Details

### type

`string`

type indicates which kind of AppArmor profile will be applied. Valid
options are: Localhost - a profile pre-loaded on the node. RuntimeDefault -
the container runtime's default profile. Unconfined - no AppArmor
enforcement.

- rule: {"string":{"in":["Unconfined","RuntimeDefault","Localhost"]}}

### localhostProfile

`string` · optional (explicit presence)

localhostProfile indicates a profile loaded on the node that should be
used. The profile must be preconfigured on the node to work. Must match the
loaded name of the profile. Must be set if and only if type is "Localhost".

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
