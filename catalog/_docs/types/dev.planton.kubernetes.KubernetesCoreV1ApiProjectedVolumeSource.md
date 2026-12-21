# KubernetesCoreV1ApiProjectedVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiProjectedVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiProjectedVolumeSource: Represents a projected volume
source.

Faithful to upstream core/v1 ProjectedVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `sources` | [`[]KubernetesCoreV1ApiVolumeProjection`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeProjection.md) |  |  |  |
| `defaultMode` | `int32` |  |  |  |
| `defaultUser` | `int64` |  |  |  |

## Field Details

### sources

[`[]KubernetesCoreV1ApiVolumeProjection`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeProjection.md)

sources is the list of volume projections. Each entry in this list handles
one source.

Its fields are described once, on the [[]KubernetesCoreV1ApiVolumeProjection](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeProjection.md) page.

- rule: Set exactly one of clusterTrustBundle, configMap, downwardAPI, podCertificate, secret, serviceAccountToken

### defaultMode

`int32` · optional (explicit presence)

defaultMode are the mode bits used to set permissions on created files by
default. Must be an octal value between 0000 and 0777 or a decimal value
between 0 and 511. YAML accepts both octal and decimal values, JSON
requires decimal values for mode bits. Directories within the path are not
affected by this setting. This might be in conflict with other options that
affect the file mode, like fsGroup, and the result can be other mode bits
set.

### defaultUser

`int64` · optional (explicit presence)

defaultUser is Optional: The owner UID of the created files by default. The
defaultUser field is only used as a fallback when the item-level user field
is unset. (Alpha) This field requires the AtomicWriteVolumeUserFields
feature gate to be enabled.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesMongodb
- KubernetesStatefulSet
