# KubernetesCoreV1ApiKeyToPath

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiKeyToPath` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiKeyToPath: Maps a string key to a path within a volume.

Faithful to upstream core/v1 KeyToPath.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `key` | `string` | yes |  |  |
| `path` | `string` | yes |  |  |
| `mode` | `int32` |  |  |  |
| `user` | `int64` |  |  |  |

## Field Details

### key

`string` · required

key is the key to project.

- rule: {"string":{"minLen":"1"}}

### path

`string` · required

path is the relative path of the file to map the key to. May not be an
absolute path. May not contain the path element '..'. May not start with
the string '..'.

- rule: {"string":{"minLen":"1"}}

### mode

`int32` · optional (explicit presence)

mode is Optional: mode bits used to set permissions on this file. Must be
an octal value between 0000 and 0777 or a decimal value between 0 and 511.
YAML accepts both octal and decimal values, JSON requires decimal values
for mode bits. If not specified, the volume defaultMode will be used. This
might be in conflict with other options that affect the file mode, like
fsGroup, and the result can be other mode bits set.

### user

`int64` · optional (explicit presence)

user is Optional: The owner UID of the created file. If specified, the
item-level user field takes precedence over defaultUser. (Alpha) This field
requires the AtomicWriteVolumeUserFields feature gate to be enabled.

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
