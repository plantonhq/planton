# EnvFromSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.EnvFromSource` -- described once here; every kind that holds it links to this page.

**EnvFromSource** imports all keys from a ConfigMap or Secret as environment variables.

Example (YAML):
```yaml
envFrom:
  - configMapRef:
      name: app-environment
  - secretRef:
      name: app-secrets
    prefix: "SECRET_"
```

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `prefix` | `string` |  |  |  |
| `configMapRef` | [`ConfigMapRef`](dev.planton.kubernetes.ConfigMapRef.md) |  |  |  |
| `secretRef` | [`SecretRef`](dev.planton.kubernetes.SecretRef.md) |  |  |  |

## Field Details

### prefix

`string`

Optional prefix prepended to each imported key name.
For example, prefix "APP_" with key "PORT" produces env var "APP_PORT".

### configMapRef

[`ConfigMapRef`](dev.planton.kubernetes.ConfigMapRef.md)

Import all keys from a ConfigMap.

Its fields are described once, on the [ConfigMapRef](dev.planton.kubernetes.ConfigMapRef.md) page.

### secretRef

[`SecretRef`](dev.planton.kubernetes.SecretRef.md)

Import all keys from a Secret.

Its fields are described once, on the [SecretRef](dev.planton.kubernetes.SecretRef.md) page.

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
- KubernetesStigmer
