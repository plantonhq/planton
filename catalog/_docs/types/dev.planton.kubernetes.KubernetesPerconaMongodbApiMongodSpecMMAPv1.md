# KubernetesPerconaMongodbApiMongodSpecMMAPv1

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiMongodSpecMMAPv1` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiMongodSpecMMAPv1 is settings of the removed
MMAPv1 engine, which current MongoDB versions ignore. Faithful to upstream
MongodSpecMMAPv1.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `nsSize` | `int32` |  |  |  |
| `smallfiles` | `bool` |  |  |  |

## Field Details

### nsSize

`int32`

The namespace file size, in MB.

### smallfiles

`bool`

Uses smaller data files.

## Used By

- KubernetesMongodb
