# KubernetesCoreV1ApiFlockerVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiFlockerVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiFlockerVolumeSource: Represents a Flocker volume mounted
by the Flocker agent. One and only one of datasetName and datasetUUID should
be set. Flocker volumes do not support ownership management or SELinux
relabeling.

Faithful to upstream core/v1 FlockerVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `datasetName` | `string` |  |  |  |
| `datasetUUID` | `string` |  |  |  |

## Field Details

### datasetName

`string`

datasetName is Name of the dataset stored as metadata -> name on the
dataset for Flocker should be considered as deprecated.

### datasetUUID

`string`

datasetUUID is the UUID of the dataset. This is unique identifier of a
Flocker dataset.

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
