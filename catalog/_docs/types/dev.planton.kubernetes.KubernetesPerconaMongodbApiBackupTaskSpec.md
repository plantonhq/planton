# KubernetesPerconaMongodbApiBackupTaskSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupTaskSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBackupTaskSpec is a scheduled backup. Faithful
to upstream BackupTaskSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `enabled` | `bool` | yes |  |  |
| `keep` | `int32` |  |  |  |
| `retention` | [`KubernetesPerconaMongodbApiBackupTaskSpecRetention`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupTaskSpecRetention.md) |  |  |  |
| `schedule` | `string` |  |  |  |
| `storageName` | `string` |  |  |  |
| `compressionType` | `string` |  |  |  |
| `compressionLevel` | `int32` |  |  |  |
| `volumeSnapshotClass` | `string` |  |  |  |
| `type` | `string` |  |  |  |

## Field Details

### name

`string` · required

The task's name.

- rule: {"string":{"minLen":"1"}}

### enabled

`bool` · required · optional (explicit presence)

Runs the task on its schedule.

- rule: {"required":true}

### keep

`int32`

Deprecated upstream: use `retention`.

### retention

[`KubernetesPerconaMongodbApiBackupTaskSpecRetention`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupTaskSpecRetention.md)

How many of this task's backups to keep.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupTaskSpecRetention](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupTaskSpecRetention.md) page.

### schedule

`string`

When the task runs, as a cron expression in UTC (`0 3 * * *`).

### storageName

`string`

The storage the task writes to (a key of `backup.storages`). The main
storage when unset.

### compressionType

`string`

The compression: `gzip`, `snappy`, `lz4`, `s2`, `pgzip`, `zstd` or
`none`.

### compressionLevel

`int32` · optional (explicit presence)

The compression level.

### volumeSnapshotClass

`string` · optional (explicit presence)

Tech preview upstream, not for production. For `type: external`: the
VolumeSnapshotClass the snapshots use.

### type

`string`

`logical` (a portable dump), `physical` (a copy of the data files, faster
for large data), `incremental`, `incremental-base`, or `external` (tech
preview upstream, not for production: volume snapshots).

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["logical","physical","incremental","incremental-base","external"]}}

## Used By

- KubernetesMongodb
