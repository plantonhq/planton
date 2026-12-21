# DigitalOceanAppImageSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppImageSource` -- described once here; every kind that holds it links to this page.

Pre-built container image. Used by services, workers, and jobs - not by
functions or static sites.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `registryType` | `enum` | yes |  |  |
| `registry` | `string` |  |  |  |
| `repository` | `string` | yes |  |  |
| `tag` | `string` |  |  |  |
| `digest` | `string` |  |  |  |
| `registryCredentials` | `string` (sensitive) |  |  |  |
| `deployOnPush` | `bool` |  |  |  |

## Field Details

### registryType

`enum` · required

Which registry hosts the image. Required.

With docr the image is pulled from the account's own DigitalOcean
Container Registry; App Platform resolves it itself, so no field here
names the registry and no reference is wired. To say that the app
depends on a DigitalOceanContainerRegistry that Planton manages -- so
the registry deploys first and the dependency is drawn -- declare it
under metadata.relationships with type `uses`.

- rule: {"required":true}

Allowed values (use exactly as shown):

- `digital_ocean_app_registry_type_unspecified`
- `docker_hub`
- `docr`
- `ghcr`

### registry

`string`

Registry hostname. Required for docker_hub and ghcr (for example ghcr.io
or a Docker Hub namespace). Must be empty for docr -- DigitalOcean's own
registry is addressed by the account, not by a hostname (see
registry_type). A hostname is not a Planton resource, so this is a
plain string, never a reference.

### repository

`string` · required

Repository name inside the registry, for example myapp/api

- rule: {"required":true,"string":{"minLen":"1"}}

### tag

`string`

Image tag. Defaults to latest on the server when both tag and digest are
omitted. Mutually exclusive with digest.

### digest

`string`

Image digest (sha256:...). Mutually exclusive with tag.

### registryCredentials

`string` · sensitive

Credentials for a private docker_hub or ghcr registry. Not used for docr
(App Platform uses the account's DigitalOcean Container Registry access).

### deployOnPush

`bool`

Redeploy when a new image matching this repository is pushed. Only
honored for docr and ghcr.

## Validation Rules

- `image_tag_xor_digest`: set tag or digest, not both - App Platform treats them as mutually exclusive image pins
- `docr_registry_empty`: leave registry empty when registry_type is docr - DigitalOcean Container Registry does not take a registry hostname here

## Used By

- DigitalOceanApp
