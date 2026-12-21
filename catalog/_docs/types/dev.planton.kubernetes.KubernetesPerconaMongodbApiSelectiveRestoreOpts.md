# KubernetesPerconaMongodbApiSelectiveRestoreOpts

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiSelectiveRestoreOpts` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiSelectiveRestoreOpts restores only some
namespaces. Faithful to upstream SelectiveRestoreOpts.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `withUsersAndRoles` | `bool` |  |  |  |
| `namespaces` | `[]string` |  |  |  |
| `nsFrom` | `string` |  |  |  |
| `nsTo` | `string` |  |  |  |

## Field Details

### withUsersAndRoles

`bool`

Restores the users and roles defined in the restored databases.

### namespaces

`[]string`

The namespaces to restore (`db.collection`, or `db.*`).

### nsFrom

`string`

A namespace to restore under another name.

### nsTo

`string`

The name `nsFrom` is restored as.

## Validation Rules

- `selective.rename_pair`: Set nsFrom and nsTo together, and to different namespaces.

## Used By

- KubernetesMongodbRestore
