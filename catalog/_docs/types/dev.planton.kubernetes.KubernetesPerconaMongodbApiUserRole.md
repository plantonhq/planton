# KubernetesPerconaMongodbApiUserRole

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiUserRole` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiUserRole is a role granted to a user. Faithful
to upstream UserRole.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `db` | `string` | yes |  |  |

## Field Details

### name

`string` · required

The role, built-in (`readWrite`, `dbAdmin`, `clusterMonitor`) or one in
`spec.roles`.

- rule: {"string":{"minLen":"1"}}

### db

`string` · required

The database the role applies to.

- rule: {"string":{"minLen":"1"}}

## Used By

- KubernetesMongodb
