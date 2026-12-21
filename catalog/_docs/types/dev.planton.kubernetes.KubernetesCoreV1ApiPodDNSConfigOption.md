# KubernetesCoreV1ApiPodDNSConfigOption

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPodDNSConfigOption` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPodDNSConfigOption defines DNS resolver options of a pod.

Faithful to upstream core/v1 PodDNSConfigOption.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` |  |  |  |
| `value` | `string` |  |  |  |

## Field Details

### name

`string`

`name` is this DNS resolver option's name. Required.

### value

`string` · optional (explicit presence)

`value` is this DNS resolver option's value.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesLangfuse
- KubernetesStatefulSet
