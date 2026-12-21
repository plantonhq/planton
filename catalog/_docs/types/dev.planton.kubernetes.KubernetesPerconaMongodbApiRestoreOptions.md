# KubernetesPerconaMongodbApiRestoreOptions

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiRestoreOptions` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiRestoreOptions tunes restores. Faithful to
upstream RestoreOptions.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `batchSize` | `int32` |  |  |  |
| `numInsertionWorkers` | `int32` |  |  |  |
| `numDownloadWorkers` | `int32` |  |  |  |
| `numParallelCollections` | `int32` |  |  |  |
| `maxDownloadBufferMb` | `int32` |  |  |  |
| `downloadChunkMb` | `int32` |  |  |  |
| `mongodLocation` | `string` |  |  |  |
| `mongodLocationMap` | `map<string, string>` |  |  |  |

## Field Details

### batchSize

`int32`

Documents inserted per batch.

### numInsertionWorkers

`int32`

Insertion workers per collection.

### numDownloadWorkers

`int32`

Parallel download workers for a physical restore.

### numParallelCollections

`int32`

Collections restored in parallel.

### maxDownloadBufferMb

`int32`

The download buffer, in MB.

### downloadChunkMb

`int32`

The download chunk, in MB.

### mongodLocation

`string`

The mongod binary a physical restore runs.

### mongodLocationMap

`map<string, string>`

Per member, the mongod binary a physical restore runs.

## Used By

- KubernetesMongodb
