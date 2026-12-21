# KubernetesPerconaMongodbApiRolePrivilege

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiRolePrivilege` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiRolePrivilege is a set of actions on one
resource. Faithful to upstream RolePrivilege.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `actions` | `[]string` | yes |  |  |
| `resource` | [`KubernetesPerconaMongodbApiRoleResource`](dev.planton.kubernetes.KubernetesPerconaMongodbApiRoleResource.md) |  |  |  |

## Field Details

### actions

`[]string` · required

MongoDB privilege actions (`find`, `insert`, `update`).

- rule: {"repeated":{"minItems":"1"}}

### resource

[`KubernetesPerconaMongodbApiRoleResource`](dev.planton.kubernetes.KubernetesPerconaMongodbApiRoleResource.md)

The database, collection or cluster the actions apply to.

Its fields are described once, on the [KubernetesPerconaMongodbApiRoleResource](dev.planton.kubernetes.KubernetesPerconaMongodbApiRoleResource.md) page.

## Used By

- KubernetesMongodb
