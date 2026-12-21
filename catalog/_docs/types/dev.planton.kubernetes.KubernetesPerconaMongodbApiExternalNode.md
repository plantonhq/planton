# KubernetesPerconaMongodbApiExternalNode

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiExternalNode` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiExternalNode is a replica set member that runs
outside this cluster. Faithful to upstream ExternalNode.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `host` | `string` | yes |  |  |
| `port` | `int32` |  |  |  |
| `priority` | `int32` | yes |  |  |
| `votes` | `int32` | yes |  |  |
| `arbiterOnly` | `bool` |  |  |  |
| `horizons` | `map<string, string>` |  |  |  |
| `tags` | `map<string, string>` |  |  |  |

## Field Details

### host

`string` · required

The member's host.

- rule: {"string":{"minLen":"1"}}

### port

`int32`

The member's port. Defaults to 27017.

### priority

`int32` · required · optional (explicit presence)

Its election priority; 0 never becomes primary.

- rule: {"required":true}

### votes

`int32` · required · optional (explicit presence)

Its votes: 0 or 1.

- rule: {"required":true}

### arbiterOnly

`bool`

Adds it as an arbiter.

### horizons

`map<string, string>`

Its split-horizon addresses.

### tags

`map<string, string>`

Its member tags.

## Used By

- KubernetesMongodb
