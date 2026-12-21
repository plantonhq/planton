# KubernetesSecretKeyRef

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesSecretKeyRef` -- described once here; every kind that holds it links to this page.

**KubernetesSecretKeyRef** is a reference to a specific key within a Kubernetes Secret.
This allows kinds to retrieve sensitive values from existing secrets rather than
storing them as plain text in the configuration.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `namespace` | `string` |  |  |  |
| `name` | `string` | yes |  |  |
| `key` | `string` | yes |  |  |
| `optional` | `bool` |  |  |  |

## Field Details

### namespace

`string`

The namespace of the Kubernetes Secret.
If not specified, defaults to the namespace where the component is deployed.
Note: Cross-namespace secret references may not be supported by all Helm charts.

### name

`string` · required

The name of the Kubernetes Secret.

- rule: {"required":true}

### key

`string` · required

The key within the Kubernetes Secret that contains the value.

- rule: {"required":true}

### optional

`bool`

If true, the env var is silently skipped when the Secret or key does not exist
(instead of blocking pod startup).

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
- KubernetesStigmer
