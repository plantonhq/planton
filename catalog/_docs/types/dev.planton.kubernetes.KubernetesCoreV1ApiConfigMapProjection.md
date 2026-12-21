# KubernetesCoreV1ApiConfigMapProjection

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapProjection` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiConfigMapProjection: Adapts a ConfigMap into a projected
volume.

The contents of the target ConfigMap's Data field will be presented in a
projected volume as files using the keys in the Data field as the file names,
unless the items element is populated with specific mappings of keys to
paths. Note that this is identical to a configmap volume source without the
default mode.

Faithful to upstream core/v1 ConfigMapProjection.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string \| valueFrom` | yes |  | KubernetesConfigMap (`status.outputs.configmap_name`) |
| `items` | [`[]KubernetesCoreV1ApiKeyToPath`](dev.planton.kubernetes.KubernetesCoreV1ApiKeyToPath.md) |  |  |  |
| `optional` | `bool` |  |  |  |

## Field Details

### name

`string | valueFrom` · required

`name` of the referent. This field is effectively required, but due to
backwards compatibility is allowed to be empty. Instances of this type with
an empty value here are almost certainly wrong. More info:
https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names

Defaults to a KubernetesConfigMap reference (its configmap_name output);
pass the literal name with `value:` for one Planton does not manage.

- references: KubernetesConfigMap (`status.outputs.configmap_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesConfigMap, name: <that resource's name>, fieldPath: status.outputs.configmap_name}}

### items

[`[]KubernetesCoreV1ApiKeyToPath`](dev.planton.kubernetes.KubernetesCoreV1ApiKeyToPath.md)

items if unspecified, each key-value pair in the Data field of the
referenced ConfigMap will be projected into the volume as a file whose name
is the key and content is the value. If specified, the listed keys will be
projected into the specified paths, and unlisted keys will not be present.
If a key is specified which is not present in the ConfigMap, the volume
setup will error unless it is marked optional. Paths must be relative and
may not contain the '..' path or start with '..'.

Its fields are described once, on the [[]KubernetesCoreV1ApiKeyToPath](dev.planton.kubernetes.KubernetesCoreV1ApiKeyToPath.md) page.

### optional

`bool` · optional (explicit presence)

optional specify whether the ConfigMap or its keys must be defined.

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
