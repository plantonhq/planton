# KubernetesPerconaMongodbApiBackupOptions

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupOptions` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBackupOptions tunes backups. Faithful to
upstream BackupOptions.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `oplogSpanMin` | `double` | yes |  |  |
| `numParallelCollections` | `int32` |  |  |  |
| `priority` | `map<string, double>` |  |  |  |
| `timeouts` | [`KubernetesPerconaMongodbApiBackupTimeouts`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupTimeouts.md) |  |  |  |

## Field Details

### oplogSpanMin

`double` · required · optional (explicit presence)

Minutes of oplog a logical backup includes.

- rule: {"required":true}

### numParallelCollections

`int32`

Collections dumped in parallel.

### priority

`map<string, double>`

Which members back up first, by member address to a priority.

### timeouts

[`KubernetesPerconaMongodbApiBackupTimeouts`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupTimeouts.md)

How long a backup may wait.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupTimeouts](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupTimeouts.md) page.

## Used By

- KubernetesMongodb
