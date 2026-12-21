# KubernetesCoreV1ApiConfigMapEnvSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapEnvSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiConfigMapEnvSource selects a ConfigMap to populate the
environment variables with.

The contents of the target ConfigMap's Data field will represent the
key-value pairs as environment variables. Keys in the BinaryData field are
not currently propagated to container env vars.

Faithful to upstream core/v1 ConfigMapEnvSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string \| valueFrom` | yes |  | KubernetesConfigMap (`status.outputs.configmap_name`) |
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

### optional

`bool` · optional (explicit presence)

Specify whether the ConfigMap must be defined.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesMongodb
