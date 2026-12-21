# KubernetesCoreV1ApiSecretVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiSecretVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiSecretVolumeSource: Adapts a Secret into a volume.

The contents of the target Secret's Data field will be presented in a volume
as files using the keys in the Data field as the file names. Secret volumes
support ownership management and SELinux relabeling.

Faithful to upstream core/v1 SecretVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `secretName` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `items` | [`[]KubernetesCoreV1ApiKeyToPath`](dev.planton.kubernetes.KubernetesCoreV1ApiKeyToPath.md) |  |  |  |
| `defaultMode` | `int32` |  |  |  |
| `optional` | `bool` |  |  |  |
| `defaultUser` | `int64` |  |  |  |

## Field Details

### secretName

`string | valueFrom`

secretName is the name of the secret in the pod's namespace to use. More
info: https://kubernetes.io/docs/concepts/storage/volumes#secret

Defaults to a KubernetesSecret reference (its secret_name output); pass the
literal name with `value:` for one Planton does not manage.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### items

[`[]KubernetesCoreV1ApiKeyToPath`](dev.planton.kubernetes.KubernetesCoreV1ApiKeyToPath.md)

items If unspecified, each key-value pair in the Data field of the
referenced Secret will be projected into the volume as a file whose name is
the key and content is the value. If specified, the listed keys will be
projected into the specified paths, and unlisted keys will not be present.
If a key is specified which is not present in the Secret, the volume setup
will error unless it is marked optional. Paths must be relative and may not
contain the '..' path or start with '..'.

Its fields are described once, on the [[]KubernetesCoreV1ApiKeyToPath](dev.planton.kubernetes.KubernetesCoreV1ApiKeyToPath.md) page.

### defaultMode

`int32` · optional (explicit presence)

defaultMode is Optional: mode bits used to set permissions on created files
by default. Must be an octal value between 0000 and 0777 or a decimal value
between 0 and 511. YAML accepts both octal and decimal values, JSON
requires decimal values for mode bits. Defaults to 0644. Directories within
the path are not affected by this setting. This might be in conflict with
other options that affect the file mode, like fsGroup, and the result can
be other mode bits set.

### optional

`bool` · optional (explicit presence)

optional field specify whether the Secret or its keys must be defined.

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
