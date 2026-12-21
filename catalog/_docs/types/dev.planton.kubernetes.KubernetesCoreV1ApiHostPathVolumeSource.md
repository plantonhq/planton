# KubernetesCoreV1ApiHostPathVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiHostPathVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiHostPathVolumeSource: Represents a host path mapped into a
pod. Host path volumes do not support ownership management or SELinux
relabeling.

Faithful to upstream core/v1 HostPathVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `path` | `string` | yes |  |  |
| `type` | `string` |  |  |  |

## Field Details

### path

`string` · required

path of the directory on the host. If the path is a symlink, it will follow
the link to the real path. More info:
https://kubernetes.io/docs/concepts/storage/volumes#hostpath

- rule: {"string":{"minLen":"1"}}

### type

`string` · optional (explicit presence)

type for HostPath Volume Defaults to "" More info:
https://kubernetes.io/docs/concepts/storage/volumes#hostpath

- rule: {"string":{"in":["","DirectoryOrCreate","Directory","FileOrCreate","File","Socket","CharDevice","BlockDevice"]}}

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
