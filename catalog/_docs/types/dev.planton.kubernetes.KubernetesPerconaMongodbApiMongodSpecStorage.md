# KubernetesPerconaMongodbApiMongodSpecStorage

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecStorage` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiMongodSpecStorage is mongod's storage engine.
Faithful to upstream MongodSpecStorage.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `engine` | `string` |  |  |  |
| `directoryPerDB` | `bool` |  |  |  |
| `syncPeriodSecs` | `int32` |  |  |  |
| `inMemory` | [`KubernetesPerconaMongodbApiMongodSpecInMemory`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecInMemory.md) |  |  |  |
| `mmapv1` | [`KubernetesPerconaMongodbApiMongodSpecMMAPv1`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecMMAPv1.md) |  |  |  |
| `wiredTiger` | [`KubernetesPerconaMongodbApiMongodSpecWiredTiger`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTiger.md) |  |  |  |

## Field Details

### engine

`string`

`wiredTiger` (the default) or `inMemory`.

### directoryPerDB

`bool`

Stores each database in its own directory.

### syncPeriodSecs

`int32`

Seconds between flushes to disk.

### inMemory

[`KubernetesPerconaMongodbApiMongodSpecInMemory`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecInMemory.md)

In-memory engine settings.

Its fields are described once, on the [KubernetesPerconaMongodbApiMongodSpecInMemory](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecInMemory.md) page.

### mmapv1

[`KubernetesPerconaMongodbApiMongodSpecMMAPv1`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecMMAPv1.md)

Settings of the removed MMAPv1 engine; ignored by current MongoDB
versions.

Its fields are described once, on the [KubernetesPerconaMongodbApiMongodSpecMMAPv1](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecMMAPv1.md) page.

### wiredTiger

[`KubernetesPerconaMongodbApiMongodSpecWiredTiger`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTiger.md)

WiredTiger settings.

Its fields are described once, on the [KubernetesPerconaMongodbApiMongodSpecWiredTiger](dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecWiredTiger.md) page.

## Used By

- KubernetesMongodb
