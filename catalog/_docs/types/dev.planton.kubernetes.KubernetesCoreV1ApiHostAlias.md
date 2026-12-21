# KubernetesCoreV1ApiHostAlias

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiHostAlias` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiHostAlias holds the mapping between IP and hostnames that
will be injected as an entry in the pod's hosts file.

Faithful to upstream core/v1 HostAlias.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `ip` | `string` | yes |  |  |
| `hostnames` | `[]string` |  |  |  |

## Field Details

### ip

`string` · required

`ip` address of the host file entry.

- rule: {"string":{"minLen":"1","ip":true}}

### hostnames

`[]string`

`hostnames` for the above IP address.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesLangfuse
- KubernetesMongodb
- KubernetesPerconaMongoOperator
- KubernetesStatefulSet
