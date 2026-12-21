# KubernetesCoreV1ApiEnvFromSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiEnvFromSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiEnvFromSource represents the source of a set of ConfigMaps
or Secrets.

Faithful to upstream core/v1 EnvFromSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `prefix` | `string` |  |  |  |
| `configMapRef` | [`KubernetesCoreV1ApiConfigMapEnvSource`](dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapEnvSource.md) |  |  |  |
| `secretRef` | [`KubernetesCoreV1ApiSecretEnvSource`](dev.planton.kubernetes.KubernetesCoreV1ApiSecretEnvSource.md) |  |  |  |

## Field Details

### prefix

`string`

Optional text to prepend to the name of each environment variable. May
consist of any printable ASCII characters except '='.

### configMapRef

[`KubernetesCoreV1ApiConfigMapEnvSource`](dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapEnvSource.md)

The ConfigMap to select from.

Its fields are described once, on the [KubernetesCoreV1ApiConfigMapEnvSource](dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapEnvSource.md) page.

### secretRef

[`KubernetesCoreV1ApiSecretEnvSource`](dev.planton.kubernetes.KubernetesCoreV1ApiSecretEnvSource.md)

The Secret to select from.

Its fields are described once, on the [KubernetesCoreV1ApiSecretEnvSource](dev.planton.kubernetes.KubernetesCoreV1ApiSecretEnvSource.md) page.

## Validation Rules

- `env_from_source.one_source`: Set exactly one of configMapRef, secretRef

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesMongodb
