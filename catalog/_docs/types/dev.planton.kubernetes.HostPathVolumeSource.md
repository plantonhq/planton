# HostPathVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.HostPathVolumeSource` -- described once here; every kind that holds it links to this page.

HostPathVolumeSource mounts a file or directory from the host node's filesystem.
Use with caution as it ties pods to specific nodes.

Common use cases:
- Log collection DaemonSets mounting /var/log
- Node monitoring agents mounting /sys or /proc
- Container runtime sockets (e.g., /var/run/docker.sock)

Example:
  hostPath:
    path: /var/log
    type: Directory

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `path` | `string` | yes |  |  |
| `type` | `string` |  |  |  |

## Field Details

### path

`string` · required

Path on the host to mount.

- rule: {"required":true}

### type

`string`

Type of the host path.
Valid values:
  "" - Empty string (default) means no check is performed before mounting
  "DirectoryOrCreate" - Create directory if it doesn't exist
  "Directory" - Directory must exist
  "FileOrCreate" - Create file if it doesn't exist
  "File" - File must exist
  "Socket" - UNIX socket must exist
  "CharDevice" - Character device must exist
  "BlockDevice" - Block device must exist

- rule: Type must be one of: "", "DirectoryOrCreate", "Directory", "FileOrCreate", "File", "Socket", "CharDevice", "BlockDevice"

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesLangfuse
- KubernetesOtelCollector
- KubernetesStatefulSet
