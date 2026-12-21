# KubernetesPerconaMongodbApiSecretKeySelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiSecretKeySelector` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiSecretKeySelector names a key in a Secret in the
cluster's namespace. Faithful to upstream SecretKeySelector.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `key` | `string` |  |  |  |

## Field Details

### name

`string | valueFrom` · required

The Secret's name. A KubernetesSecret by default.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### key

`string`

The key within the Secret. Defaults to `password`.

## Used By

- KubernetesMongodb
