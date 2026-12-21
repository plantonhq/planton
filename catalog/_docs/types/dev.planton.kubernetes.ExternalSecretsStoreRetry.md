# ExternalSecretsStoreRetry

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ExternalSecretsStoreRetry` -- described once here; every kind that holds it links to this page.

Retry posture for failed backend reads.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `maxRetries` | `int32` |  |  |  |
| `retryInterval` | `string` |  |  |  |

## Field Details

### maxRetries

`int32` · optional (explicit presence)

Maximum retry attempts for a failed backend call.

- rule: {"int32":{"gte":0}}

### retryInterval

`string`

Interval between retries (Go duration, e.g. "10s").

- rule: {"string":{"pattern":"^$|^([0-9]+(\\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$"}}

## Used By

- KubernetesClusterSecretStore
- KubernetesSecretStore
