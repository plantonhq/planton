# DigitalOceanAppGithubSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppGithubSource` -- described once here; every kind that holds it links to this page.

Linked GitHub repository. deploy_on_push requires the DigitalOcean account
to have GitHub connected in the control panel.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `repo` | `string` | yes |  |  |
| `branch` | `string` | yes |  |  |
| `deployOnPush` | `bool` |  |  |  |

## Field Details

### repo

`string` · required

Repository in owner/repo form, for example plantonhq/demo

- rule: {"required":true,"string":{"pattern":"^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$"}}

### branch

`string` · required

Branch to deploy. Example: main

- rule: {"required":true,"string":{"minLen":"1"}}

### deployOnPush

`bool`

Redeploy automatically when this branch is pushed.

## Used By

- DigitalOceanApp
- DigitalOceanFunction
