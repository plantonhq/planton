# KubernetesPerconaMongodbApiPITRSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiPITRSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiPITRSpec is point-in-time recovery: the oplog
streamed to the main storage between backups. Faithful to upstream
PITRSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `enabled` | `bool` |  |  |  |
| `oplogSpanMin` | `double` |  |  |  |
| `oplogOnly` | `bool` |  |  |  |
| `compressionType` | `string` |  |  |  |
| `compressionLevel` | `int32` |  |  |  |

## Field Details

### enabled

`bool`

Streams the oplog. Needs at least one completed backup to start from.

### oplogSpanMin

`double`

How often, in minutes, an oplog chunk is uploaded. The window of data a
failure can lose.

### oplogOnly

`bool`

Keeps streaming the oplog even without a base backup.

### compressionType

`string`

The chunks' compression.

### compressionLevel

`int32` · optional (explicit presence)

The compression level.

## Used By

- KubernetesMongodb
