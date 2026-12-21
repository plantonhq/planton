# KubernetesPerconaMongodbApiPITRestoreSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiPITRestoreSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiPITRestoreSpec is how far a restore replays the
oplog. Faithful to upstream PITRestoreSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `type` | `string` |  |  |  |
| `date` | `string` |  |  |  |

## Field Details

### type

`string`

`date` (replay up to `date`) or `latest` (replay every chunk).

### date

`string` · optional (explicit presence)

The moment to stop at, in UTC: `YYYY-MM-DD HH:MM:SS`.

## Validation Rules

- `pitr.date_format`: With type date, set date as YYYY-MM-DD HH:MM:SS (UTC).
- `pitr.latest_has_no_date`: type latest replays every chunk there is; leave date unset.

## Used By

- KubernetesMongodbRestore
