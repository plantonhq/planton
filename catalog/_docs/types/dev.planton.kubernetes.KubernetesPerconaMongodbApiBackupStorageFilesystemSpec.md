# KubernetesPerconaMongodbApiBackupStorageFilesystemSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageFilesystemSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBackupStorageFilesystemSpec is a path every
backup agent mounts. Faithful to upstream BackupStorageFilesystemSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `path` | `string` | yes |  |  |

## Field Details

### path

`string` · required

The path, inside the agent container, of a volume every agent shares
(mount it with `backup.volumeMounts`).

- rule: {"string":{"minLen":"1"}}

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
