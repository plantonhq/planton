# KubernetesSecretKey

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesSecretKey` -- described once here; every kind that holds it links to this page.

**KubernetesSecretKey** is a wrapper for referencing a specific key within a Kubernetes Secret.
It is used to access sensitive data stored in secrets, such as passwords or API keys.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` |  |  |  |
| `key` | `string` |  |  |  |

## Field Details

### name

`string`

The name of the Kubernetes Secret.

### key

`string`

The key within the Kubernetes Secret.

## Used By

- KubernetesFlagd
- KubernetesGoFeatureFlag
- KubernetesLangfuse
- KubernetesOpenBao
