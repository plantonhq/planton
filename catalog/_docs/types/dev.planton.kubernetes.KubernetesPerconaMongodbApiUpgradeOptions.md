# KubernetesPerconaMongodbApiUpgradeOptions

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiUpgradeOptions` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiUpgradeOptions is automatic upgrades through
Percona's version service. Faithful to upstream UpgradeOptions.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `versionServiceEndpoint` | `string` |  |  |  |
| `apply` | `string` |  |  |  |
| `schedule` | `string` |  |  |  |
| `setFCV` | `bool` |  |  |  |

## Field Details

### versionServiceEndpoint

`string`

The version service. Defaults to `https://check.percona.com`.

### apply

`string`

What to upgrade to: `disabled` (the safe choice: versions move only when
the manifest moves them), `recommended`, `latest`, or a MongoDB version.

### schedule

`string`

When the operator checks for upgrades, as a cron expression.

### setFCV

`bool`

Raises the feature compatibility version after a major upgrade.

## Used By

- KubernetesMongodb
