# ConfigMapRef

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ConfigMapRef` -- described once here; every kind that holds it links to this page.

**ConfigMapRef** references an entire Kubernetes ConfigMap for bulk envFrom import.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `optional` | `bool` |  |  |  |

## Field Details

### name

`string` · required

Name of the ConfigMap.

- rule: {"required":true}

### optional

`bool`

If true, the ConfigMap is allowed to not exist without blocking pod startup.

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
- KubernetesStigmer
