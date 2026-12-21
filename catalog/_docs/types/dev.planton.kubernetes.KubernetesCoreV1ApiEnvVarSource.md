# KubernetesCoreV1ApiEnvVarSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiEnvVarSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiEnvVarSource represents a source for the value of an
EnvVar.

Faithful to upstream core/v1 EnvVarSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `fieldRef` | [`KubernetesCoreV1ApiObjectFieldSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiObjectFieldSelector.md) |  |  |  |
| `resourceFieldRef` | [`KubernetesCoreV1ApiResourceFieldSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceFieldSelector.md) |  |  |  |
| `configMapKeyRef` | [`KubernetesCoreV1ApiConfigMapKeySelector`](dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapKeySelector.md) |  |  |  |
| `secretKeyRef` | [`KubernetesCoreV1ApiSecretKeySelector`](dev.planton.kubernetes.KubernetesCoreV1ApiSecretKeySelector.md) |  |  |  |
| `fileKeyRef` | [`KubernetesCoreV1ApiFileKeySelector`](dev.planton.kubernetes.KubernetesCoreV1ApiFileKeySelector.md) |  |  |  |

## Field Details

### fieldRef

[`KubernetesCoreV1ApiObjectFieldSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiObjectFieldSelector.md)

Selects a field of the pod: supports metadata.name, metadata.namespace,
`metadata.labels['<KEY>']`, `metadata.annotations['<KEY>']`, spec.nodeName,
spec.serviceAccountName, status.hostIP, status.podIP, status.podIPs.

Its fields are described once, on the [KubernetesCoreV1ApiObjectFieldSelector](dev.planton.kubernetes.KubernetesCoreV1ApiObjectFieldSelector.md) page.

### resourceFieldRef

[`KubernetesCoreV1ApiResourceFieldSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceFieldSelector.md)

Selects a resource of the container: only resources limits and requests
(limits.cpu, limits.memory, limits.ephemeral-storage, requests.cpu,
requests.memory and requests.ephemeral-storage) are currently supported.

Its fields are described once, on the [KubernetesCoreV1ApiResourceFieldSelector](dev.planton.kubernetes.KubernetesCoreV1ApiResourceFieldSelector.md) page.

### configMapKeyRef

[`KubernetesCoreV1ApiConfigMapKeySelector`](dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapKeySelector.md)

Selects a key of a ConfigMap.

Its fields are described once, on the [KubernetesCoreV1ApiConfigMapKeySelector](dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapKeySelector.md) page.

### secretKeyRef

[`KubernetesCoreV1ApiSecretKeySelector`](dev.planton.kubernetes.KubernetesCoreV1ApiSecretKeySelector.md)

Selects a key of a secret in the pod's namespace.

Its fields are described once, on the [KubernetesCoreV1ApiSecretKeySelector](dev.planton.kubernetes.KubernetesCoreV1ApiSecretKeySelector.md) page.

### fileKeyRef

[`KubernetesCoreV1ApiFileKeySelector`](dev.planton.kubernetes.KubernetesCoreV1ApiFileKeySelector.md)

`fileKeyRef` selects a key of the env file. Requires the EnvFiles feature
gate to be enabled.

Its fields are described once, on the [KubernetesCoreV1ApiFileKeySelector](dev.planton.kubernetes.KubernetesCoreV1ApiFileKeySelector.md) page.

## Validation Rules

- `env_var_source.one_source`: Set exactly one of configMapKeyRef, fieldRef, fileKeyRef, resourceFieldRef, secretKeyRef

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesMongodb
- KubernetesMongodbClusterSync
