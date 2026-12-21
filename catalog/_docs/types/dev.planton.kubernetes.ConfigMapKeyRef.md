# ConfigMapKeyRef

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ConfigMapKeyRef` -- described once here; every kind that holds it links to this page.

**ConfigMapKeyRef** selects a specific key from a Kubernetes ConfigMap.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `key` | `string` | yes |  |  |
| `optional` | `bool` |  |  |  |

## Field Details

### name

`string` · required

Name of the ConfigMap.

- rule: {"required":true}

### key

`string` · required

Key within the ConfigMap.

- rule: {"required":true}

### optional

`bool`

If true, the env var is silently skipped when the ConfigMap or key does not exist
(instead of blocking pod startup).

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
- KubernetesStigmer
