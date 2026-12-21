# DigitalOceanAppEnvVar

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.digitalocean.DigitalOceanAppEnvVar` -- described once here; every kind that holds it links to this page.

One environment variable on an app or a component.
The provider models this as env { key, value, scope, type } where type is
GENERAL or SECRET. The oneof below is that type discriminator: pick
plaintext for GENERAL, secret for SECRET (the secret branch is stored in
App Platform's secret store and never logged).

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `key` | `string` | yes |  |  |
| `plaintext` | `string` |  |  |  |
| `secret` | `string` (sensitive) |  |  |  |
| `scope` | `enum` |  |  |  |

## Field Details

### key

`string` · required

Variable name, for example DATABASE_URL or NODE_ENV.

- rule: {"required":true,"string":{"minLen":"1"}}

### plaintext

`string`

Non-secret value. Visible in the App Platform UI and in build logs.

### secret

`string` · sensitive

Secret value (API keys, database URLs, tokens). Stored in App Platform's
secret store; the IaC modules send type=SECRET.

### scope

`enum`

When the variable is injected. Omit to use run_and_build_time.

Allowed values (use exactly as shown):

- `digital_ocean_app_env_scope_unspecified`
- `run_and_build_time` -- Injected during the build and at runtime (provider default).
- `run_time` -- Injected only at runtime.
- `build_time` -- Injected only during the build.
- `unset` -- Provider UNSET - treated as run_and_build_time by the API.

## Validation Rules

- `env_value_present`: set either plaintext or secret for this environment variable - App Platform needs a value

## Used By

- DigitalOceanApp
- DigitalOceanFunction
