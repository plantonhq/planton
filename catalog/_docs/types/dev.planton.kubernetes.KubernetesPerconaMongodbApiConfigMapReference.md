# KubernetesPerconaMongodbApiConfigMapReference

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiConfigMapReference` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiConfigMapReference names a ConfigMap in the
cluster's namespace. Faithful to upstream ConfigMapReference.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string \| valueFrom` |  |  | KubernetesConfigMap (`status.outputs.configmap_name`) |

## Field Details

### name

`string | valueFrom`

The ConfigMap's name. A KubernetesConfigMap by default.

- references: KubernetesConfigMap (`status.outputs.configmap_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesConfigMap, name: <that resource's name>, fieldPath: status.outputs.configmap_name}}

## Used By

- KubernetesMongodb
