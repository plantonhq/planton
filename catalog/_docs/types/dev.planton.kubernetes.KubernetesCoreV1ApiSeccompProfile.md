# KubernetesCoreV1ApiSeccompProfile

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiSeccompProfile` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiSeccompProfile defines a pod/container's seccomp profile
settings. Only one profile source may be set.

Faithful to upstream core/v1 SeccompProfile.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `type` | `string` |  |  |  |
| `localhostProfile` | `string` |  |  |  |

## Field Details

### type

`string`

type indicates which kind of seccomp profile will be applied. Valid options
are:

Localhost - a profile defined in a file on the node should be used.
RuntimeDefault - the container runtime default profile should be used.
Unconfined - no profile should be applied.

- rule: {"string":{"in":["Unconfined","RuntimeDefault","Localhost"]}}

### localhostProfile

`string` · optional (explicit presence)

localhostProfile indicates a profile defined in a file on the node should
be used. The profile must be preconfigured on the node to work. Must be a
descending path, relative to the kubelet's configured seccomp profile
location. Must be set if type is "Localhost". Must NOT be set for any other
type.

## Validation Rules

- `seccomp_profile.localhost_profile`: localhostProfile is required when type is Localhost, and must be unset for any other type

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
