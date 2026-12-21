# KubernetesPerconaMongodbApiBackupTaskSpecRetention

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupTaskSpecRetention` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBackupTaskSpecRetention is how many of a task's
backups are kept. Faithful to upstream BackupTaskSpecRetention.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `count` | `int32` |  |  |  |
| `type` | `string` |  |  |  |
| `deleteFromStorage` | `bool` |  |  |  |

## Field Details

### count

`int32`

The number of backups to keep.

### type

`string`

How retention is counted: `count`.

- rule: {"string":{"in":["count"]}}

### deleteFromStorage

`bool` · optional (explicit presence)

Deletes the older backups' data from storage, not only their records.

## Used By

- KubernetesMongodb
