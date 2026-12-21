# KubernetesPerconaMongodbApiHookScriptSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiHookScriptSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiHookScriptSpec is a script the operator runs
before the database process starts. Faithful to upstream HookScriptSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `script` | `string` |  |  |  |
| `configMapRef` | [`KubernetesPerconaMongodbApiConfigMapReference`](dev.planton.kubernetes.KubernetesPerconaMongodbApiConfigMapReference.md) |  |  |  |

## Field Details

### script

`string`

The script, inline.

### configMapRef

[`KubernetesPerconaMongodbApiConfigMapReference`](dev.planton.kubernetes.KubernetesPerconaMongodbApiConfigMapReference.md)

A ConfigMap holding the script, instead of `script`.

Its fields are described once, on the [KubernetesPerconaMongodbApiConfigMapReference](dev.planton.kubernetes.KubernetesPerconaMongodbApiConfigMapReference.md) page.

## Used By

- KubernetesMongodb
