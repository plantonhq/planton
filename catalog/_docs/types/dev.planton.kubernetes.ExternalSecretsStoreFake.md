# ExternalSecretsStoreFake

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ExternalSecretsStoreFake` -- described once here; every kind that holds it links to this page.

Fake backend: serves the declared entries. Test/sandbox only.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `data` | [`[]ExternalSecretsStoreFakeEntry`](dev.planton.kubernetes.ExternalSecretsStoreFakeEntry.md) | yes |  |  |

## Field Details

### data

[`[]ExternalSecretsStoreFakeEntry`](dev.planton.kubernetes.ExternalSecretsStoreFakeEntry.md) · required

The key/value entries this store serves.

Its fields are described once, on the [[]ExternalSecretsStoreFakeEntry](dev.planton.kubernetes.ExternalSecretsStoreFakeEntry.md) page.

- rule: {"repeated":{"minItems":"1"}}

## Used By

- KubernetesClusterSecretStore
- KubernetesSecretStore
