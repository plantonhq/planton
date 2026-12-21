# KubernetesPerconaMongodbApiSnapshotInfos

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiSnapshotInfos` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiSnapshotInfos is a recorded volume snapshot of
an external backup. Faithful to upstream SnapshotInfo.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `journalSnapshotName` | `string` |  |  |  |
| `replsetName` | `string` |  |  |  |
| `snapshotName` | `string` |  |  |  |

## Field Details

### journalSnapshotName

`string`

The journal volume's snapshot.

### replsetName

`string`

The replica set it belongs to.

### snapshotName

`string`

The data volume's snapshot.

## Used By

- KubernetesMongodbRestore
