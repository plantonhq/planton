# KubernetesPerconaMongodbApiReplsetOverride

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiReplsetOverride` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiReplsetOverride overrides one member's entry in
the replica set configuration. Faithful to upstream ReplsetOverride.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `horizons` | `map<string, string>` |  |  |  |
| `host` | `string` |  |  |  |
| `priority` | `int32` |  |  |  |
| `tags` | `map<string, string>` |  |  |  |

## Field Details

### horizons

`map<string, string>`

Its split-horizon addresses.

### host

`string`

The address other members and clients reach it at.

### priority

`int32`

Its election priority.

### tags

`map<string, string>`

Its member tags.

## Used By

- KubernetesMongodb
