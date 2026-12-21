# KubernetesPerconaMongodbApiUnsafeFlags

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiUnsafeFlags` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiUnsafeFlags turns off the operator's production
safety checks, one at a time. Each is for development only. Faithful to
upstream UnsafeFlags.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `tls` | `bool` |  |  |  |
| `replsetSize` | `bool` |  |  |  |
| `mongosSize` | `bool` |  |  |  |
| `terminationGracePeriod` | `bool` |  |  |  |
| `backupIfUnhealthy` | `bool` |  |  |  |

## Field Details

### tls

`bool`

Allows `tls.mode: disabled`.

### replsetSize

`bool`

Allows a replica set smaller than 3 members, an even size without an
arbiter, or more than one arbiter.

### mongosSize

`bool`

Allows fewer than 2 mongos routers.

### terminationGracePeriod

`bool`

Allows a termination grace period under 30 seconds.

### backupIfUnhealthy

`bool`

Lets scheduled backups run while the cluster is unhealthy.

## Used By

- KubernetesMongodb
