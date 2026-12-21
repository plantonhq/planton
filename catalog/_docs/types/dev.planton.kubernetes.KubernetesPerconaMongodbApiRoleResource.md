# KubernetesPerconaMongodbApiRoleResource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiRoleResource` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiRoleResource is the target of a privilege: a
database and collection, or the cluster. Faithful to upstream RoleResource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `collection` | `string` |  |  |  |
| `db` | `string` |  |  |  |
| `cluster` | `bool` |  |  |  |

## Field Details

### collection

`string`

The collection; empty means every collection.

### db

`string`

The database; empty means every database.

### cluster

`bool` · optional (explicit presence)

Targets the cluster itself instead of a database.

## Used By

- KubernetesMongodb
