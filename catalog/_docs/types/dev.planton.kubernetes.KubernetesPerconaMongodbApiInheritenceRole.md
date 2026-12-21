# KubernetesPerconaMongodbApiInheritenceRole

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiInheritenceRole` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiInheritenceRole is a role another role inherits.
Faithful to upstream InheritenceRole.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `role` | `string` | yes |  |  |
| `db` | `string` | yes |  |  |

## Field Details

### role

`string` · required

The inherited role's name.

- rule: {"string":{"minLen":"1"}}

### db

`string` · required

The database it is defined in.

- rule: {"string":{"minLen":"1"}}

## Used By

- KubernetesMongodb
