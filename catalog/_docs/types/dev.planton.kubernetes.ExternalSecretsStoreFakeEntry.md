# ExternalSecretsStoreFakeEntry

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ExternalSecretsStoreFakeEntry` -- described once here; every kind that holds it links to this page.

One fake-store entry.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `key` | `string` | yes |  |  |
| `value` | `string` | yes |  |  |
| `version` | `string` |  |  |  |

## Field Details

### key

`string` · required

Remote key an ExternalSecret's remoteRef.key addresses.

- rule: {"required":true}

### value

`string` · required

Value served for the key.

- rule: {"required":true}

### version

`string`

Optional version gate: when set, only a remoteRef with the SAME version
string finds this entry (empty matches empty).

## Used By

- KubernetesClusterSecretStore
- KubernetesSecretStore
