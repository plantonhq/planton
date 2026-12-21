# ResourceFieldRef

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ResourceFieldRef` -- described once here; every kind that holds it links to this page.

**ResourceFieldRef** selects a resource quantity from the container spec.

Supported resources: limits.cpu, limits.memory, limits.ephemeral-storage,
requests.cpu, requests.memory, requests.ephemeral-storage.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `containerName` | `string` |  |  |  |
| `resource` | `string` | yes |  |  |
| `divisor` | `string` |  |  |  |

## Field Details

### containerName

`string`

Container name. Required for init containers; defaults to the current
container for regular containers.

### resource

`string` · required

Resource to select (e.g., "limits.cpu", "requests.memory").

- rule: {"required":true}

### divisor

`string`

Specifies the output format of the exposed resource.
For CPU: "1" means cores. For memory: "1", "1Ki", "1Mi", "1Gi".

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
- KubernetesStigmer
