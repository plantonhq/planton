# DigitalOceanAppGitSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppGitSource` -- described once here; every kind that holds it links to this page.

Generic git remote. Use this when the repo is public or when App Platform
should clone via HTTPS without a linked GitHub/GitLab/Bitbucket account.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `repoCloneUrl` | `string` | yes |  |  |
| `branch` | `string` | yes |  |  |

## Field Details

### repoCloneUrl

`string` · required

HTTPS or git clone URL, for example https://github.com/example/app.git

- rule: {"required":true,"string":{"minLen":"1"}}

### branch

`string` · required

Branch to deploy. Example: main

- rule: {"required":true,"string":{"minLen":"1"}}

## Used By

- DigitalOceanApp
- DigitalOceanFunction
