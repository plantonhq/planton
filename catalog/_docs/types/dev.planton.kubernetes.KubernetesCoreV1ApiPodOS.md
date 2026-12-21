# KubernetesCoreV1ApiPodOS

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPodOS` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPodOS defines the OS parameters of a pod.

Faithful to upstream core/v1 PodOS.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |

## Field Details

### name

`string` · required

`name` is the name of the operating system. The currently supported values
are linux and windows. Additional value may be defined in future and can be
one of:
https://github.com/opencontainers/runtime-spec/blob/master/config.md#platform-specific-configuration
Clients should expect to handle additional values and treat unrecognized
values in this field as os: null.

- rule: {"string":{"minLen":"1"}}

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
