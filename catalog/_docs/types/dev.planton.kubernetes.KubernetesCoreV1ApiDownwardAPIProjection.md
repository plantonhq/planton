# KubernetesCoreV1ApiDownwardAPIProjection

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIProjection` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiDownwardAPIProjection: Represents downward API info for
projecting into a projected volume. Note that this is identical to a
downwardAPI volume source without the default mode.

Faithful to upstream core/v1 DownwardAPIProjection.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `items` | [`[]KubernetesCoreV1ApiDownwardAPIVolumeFile`](dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIVolumeFile.md) |  |  |  |

## Field Details

### items

[`[]KubernetesCoreV1ApiDownwardAPIVolumeFile`](dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIVolumeFile.md)

`items` is a list of DownwardAPIVolume file.

Its fields are described once, on the [[]KubernetesCoreV1ApiDownwardAPIVolumeFile](dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIVolumeFile.md) page.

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
