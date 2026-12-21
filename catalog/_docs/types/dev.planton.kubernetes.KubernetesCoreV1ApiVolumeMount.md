# KubernetesCoreV1ApiVolumeMount

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiVolumeMount` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiVolumeMount describes a mounting of a Volume within a
container.

Faithful to upstream core/v1 VolumeMount.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `readOnly` | `bool` |  |  |  |
| `recursiveReadOnly` | `string` |  |  |  |
| `mountPath` | `string` | yes |  |  |
| `subPath` | `string` |  |  |  |
| `mountPropagation` | `string` |  |  |  |
| `subPathExpr` | `string` |  |  |  |
| `bindMountOptions` | `[]string` |  |  |  |

## Field Details

### name

`string` · required

This must match the Name of a Volume.

- rule: {"string":{"minLen":"1"}}

### readOnly

`bool`

Mounted read-only if true, read-write otherwise (false or unspecified).
Defaults to false.

### recursiveReadOnly

`string` · optional (explicit presence)

`recursiveReadOnly` specifies whether read-only mounts should be handled
recursively.

If ReadOnly is false, this field has no meaning and must be unspecified.

If ReadOnly is true, and this field is set to Disabled, the mount is not
made recursively read-only.  If this field is set to IfPossible, the mount
is made recursively read-only, if it is supported by the container runtime.
If this field is set to Enabled, the mount is made recursively read-only if
it is supported by the container runtime, otherwise the pod will not be
started and an error will be generated to indicate the reason.

If this field is set to IfPossible or Enabled, MountPropagation must be set
to None (or be unspecified, which defaults to None).

If this field is not specified, it is treated as an equivalent of Disabled.

- rule: {"string":{"in":["Disabled","IfPossible","Enabled"]}}

### mountPath

`string` · required

Path within the container at which the volume should be mounted.

- rule: {"string":{"minLen":"1"}}

### subPath

`string`

Path within the volume from which the container's volume should be mounted.
Defaults to "" (volume's root).

### mountPropagation

`string` · optional (explicit presence)

mountPropagation determines how mounts are propagated from the host to
container and the other way around. When not set, MountPropagationNone is
used. This field is beta in 1.10. When RecursiveReadOnly is set to
IfPossible or to Enabled, MountPropagation must be None or unspecified
(which defaults to None).

- rule: {"string":{"in":["None","HostToContainer","Bidirectional"]}}

### subPathExpr

`string`

Expanded path within the volume from which the container's volume should be
mounted. Behaves similarly to SubPath but environment variable references
$(VAR_NAME) are expanded using the container's environment. Defaults to ""
(volume's root). SubPathExpr and SubPath are mutually exclusive.

### bindMountOptions

`[]string`

bindMountOptions is the list of additional bind mount options to apply when
mounting this volume into the container. Allowed values are noexec, nodev,
and nosuid. These are Linux mount options and have no effect on Windows
nodes. This field is not supported with image volumes. This is an alpha
field and requires enabling the VolumeBindMountOptions feature gate.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesMongodb
