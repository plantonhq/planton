# KubernetesCoreV1ApiConfigMapKeySelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapKeySelector` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiConfigMapKeySelector: Selects a key from a ConfigMap.

Faithful to upstream core/v1 ConfigMapKeySelector.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string \| valueFrom` | yes |  | KubernetesConfigMap (`status.outputs.configmap_name`) |
| `key` | `string` | yes |  |  |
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

### key

`string` · required

The key to select from the ConfigMap's Data field. Keys in the BinaryData
field are not currently propagated to container env vars.

- rule: {"string":{"minLen":"1"}}

### optional

`bool` · optional (explicit presence)

Specify whether the ConfigMap or its key must be defined.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesMongodb
- KubernetesMongodbClusterSync
