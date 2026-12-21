# KubernetesPerconaMongodbApiBackupConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupConfig` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBackupConfig is PBM's own tuning. Faithful to
upstream BackupConfig.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `backupOptions` | [`KubernetesPerconaMongodbApiBackupOptions`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupOptions.md) |  |  |  |
| `restoreOptions` | [`KubernetesPerconaMongodbApiRestoreOptions`](dev.planton.kubernetes.KubernetesPerconaMongodbApiRestoreOptions.md) |  |  |  |

## Field Details

### backupOptions

[`KubernetesPerconaMongodbApiBackupOptions`](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupOptions.md)

Tuning for backups.

Its fields are described once, on the [KubernetesPerconaMongodbApiBackupOptions](dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupOptions.md) page.

### restoreOptions

[`KubernetesPerconaMongodbApiRestoreOptions`](dev.planton.kubernetes.KubernetesPerconaMongodbApiRestoreOptions.md)

Tuning for restores.

Its fields are described once, on the [KubernetesPerconaMongodbApiRestoreOptions](dev.planton.kubernetes.KubernetesPerconaMongodbApiRestoreOptions.md) page.

## Used By

- KubernetesMongodb
