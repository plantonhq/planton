# KubernetesCoreV1ApiVolumeDevice

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiVolumeDevice` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiVolumeDevice: volumeDevice describes a mapping of a raw
block device within a container.

Faithful to upstream core/v1 VolumeDevice.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `devicePath` | `string` | yes |  |  |

## Field Details

### name

`string` · required

name must match the name of a persistentVolumeClaim in the pod.

- rule: {"string":{"minLen":"1"}}

### devicePath

`string` · required

devicePath is the path inside of the container that the device will be
mapped to.

- rule: {"string":{"minLen":"1"}}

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
