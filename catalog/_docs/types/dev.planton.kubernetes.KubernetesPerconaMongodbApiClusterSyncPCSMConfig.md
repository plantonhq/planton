# KubernetesPerconaMongodbApiClusterSyncPCSMConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiClusterSyncPCSMConfig` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiClusterSyncPCSMConfig is PCSM's logging.
Faithful to upstream ClusterSyncPCSMConfig.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `logLevel` | `string` |  |  |  |
| `logJSON` | `bool` |  |  |  |

## Field Details

### logLevel

`string`

`debug`, `info`, `warn` or `error`.

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["debug","info","warn","error"]}}

### logJSON

`bool` · optional (explicit presence)

Writes logs as JSON.

## Used By

- KubernetesMongodbClusterSync
