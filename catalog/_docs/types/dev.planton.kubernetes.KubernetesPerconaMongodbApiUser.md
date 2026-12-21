# KubernetesPerconaMongodbApiUser

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiUser` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiUser is an application user the operator creates
and keeps in sync. Faithful to upstream User.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `db` | `string` |  |  |  |
| `passwordSecretRef` | [`KubernetesPerconaMongodbApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPerconaMongodbApiSecretKeySelector.md) |  |  |  |
| `roles` | [`[]KubernetesPerconaMongodbApiUserRole`](dev.planton.kubernetes.KubernetesPerconaMongodbApiUserRole.md) | yes |  |  |

## Field Details

### name

`string` · required

The user's name.

- rule: {"string":{"minLen":"1"}}

### db

`string`

The authentication database. Defaults to `admin`.

### passwordSecretRef

[`KubernetesPerconaMongodbApiSecretKeySelector`](dev.planton.kubernetes.KubernetesPerconaMongodbApiSecretKeySelector.md)

The Secret and key holding the user's password. When the Secret does not
exist the operator generates a password and creates it.

Its fields are described once, on the [KubernetesPerconaMongodbApiSecretKeySelector](dev.planton.kubernetes.KubernetesPerconaMongodbApiSecretKeySelector.md) page.

### roles

[`[]KubernetesPerconaMongodbApiUserRole`](dev.planton.kubernetes.KubernetesPerconaMongodbApiUserRole.md) · required

The roles granted to the user.

Its fields are described once, on the [[]KubernetesPerconaMongodbApiUserRole](dev.planton.kubernetes.KubernetesPerconaMongodbApiUserRole.md) page.

- rule: {"repeated":{"minItems":"1"}}

## Used By

- KubernetesMongodb
