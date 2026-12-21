# DigitalOceanAppBitbucketSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppBitbucketSource` -- described once here; every kind that holds it links to this page.

Linked Bitbucket repository. Same shape as GitHub.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `repo` | `string` | yes |  |  |
| `branch` | `string` | yes |  |  |
| `deployOnPush` | `bool` |  |  |  |

## Field Details

### repo

`string` · required

- rule: {"required":true,"string":{"pattern":"^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$"}}

### branch

`string` · required

- rule: {"required":true,"string":{"minLen":"1"}}

### deployOnPush

`bool`

## Used By

- DigitalOceanApp
- DigitalOceanFunction
