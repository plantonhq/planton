# KubernetesPerconaMongodbApiBackupTimeouts

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupTimeouts` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBackupTimeouts bounds how long a backup may
wait. Faithful to upstream BackupTimeouts.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `startingStatus` | `int32` |  |  |  |

## Field Details

### startingStatus

`int32` · optional (explicit presence)

Seconds a backup may take to start.

## Used By

- KubernetesMongodb
