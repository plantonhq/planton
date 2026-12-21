# KubernetesPerconaMongodbApiRole

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiRole` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiRole is a custom MongoDB role the operator
creates and keeps in sync. Faithful to upstream Role.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `role` | `string` | yes |  |  |
| `db` | `string` | yes |  |  |
| `privileges` | [`[]KubernetesPerconaMongodbApiRolePrivilege`](dev.planton.kubernetes.KubernetesPerconaMongodbApiRolePrivilege.md) | yes |  |  |
| `authenticationRestrictions` | [`[]KubernetesPerconaMongodbApiRoleAuthenticationRestriction`](dev.planton.kubernetes.KubernetesPerconaMongodbApiRoleAuthenticationRestriction.md) |  |  |  |
| `roles` | [`[]KubernetesPerconaMongodbApiInheritenceRole`](dev.planton.kubernetes.KubernetesPerconaMongodbApiInheritenceRole.md) |  |  |  |

## Field Details

### role

`string` · required

The role's name.

- rule: {"string":{"minLen":"1"}}

### db

`string` · required

The database the role is defined in.

- rule: {"string":{"minLen":"1"}}

### privileges

[`[]KubernetesPerconaMongodbApiRolePrivilege`](dev.planton.kubernetes.KubernetesPerconaMongodbApiRolePrivilege.md) · required

The actions the role allows, each on a resource.

Its fields are described once, on the [[]KubernetesPerconaMongodbApiRolePrivilege](dev.planton.kubernetes.KubernetesPerconaMongodbApiRolePrivilege.md) page.

- rule: {"repeated":{"minItems":"1"}}

### authenticationRestrictions

[`[]KubernetesPerconaMongodbApiRoleAuthenticationRestriction`](dev.planton.kubernetes.KubernetesPerconaMongodbApiRoleAuthenticationRestriction.md)

Where users with this role may connect from and to.

Its fields are described once, on the [[]KubernetesPerconaMongodbApiRoleAuthenticationRestriction](dev.planton.kubernetes.KubernetesPerconaMongodbApiRoleAuthenticationRestriction.md) page.

### roles

[`[]KubernetesPerconaMongodbApiInheritenceRole`](dev.planton.kubernetes.KubernetesPerconaMongodbApiInheritenceRole.md)

Roles this role inherits.

Its fields are described once, on the [[]KubernetesPerconaMongodbApiInheritenceRole](dev.planton.kubernetes.KubernetesPerconaMongodbApiInheritenceRole.md) page.

## Used By

- KubernetesMongodb
