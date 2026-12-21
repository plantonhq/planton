# SecretEnvRemoteRef

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.SecretEnvRemoteRef` -- described once here; every kind that holds it links to this page.

**SecretEnvRemoteRef** names where a secret's value lives in an
external-secrets store: the store's own key, and optionally one property
within it. It is external-secrets' `remoteRef`, narrowed to what an
environment variable needs.

Example (YAML):
```yaml
remoteRef:
  key: planton--acme--env--prod--rating-engine-api-key
```
A Vault or OpenBao entry holding several values names the one it wants:
```yaml
remoteRef:
  key: kv/apps/motor-quote-api
  property: rating_engine_api_key
```

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `key` | `string` | yes |  |  |
| `property` | `string` |  |  |  |

## Field Details

### key

`string` · required

The key the store's backend holds the secret under (an Azure Key Vault
secret name, an AWS Secrets Manager or GCP Secret Manager secret name, a
Vault or OpenBao path). Key names may contain '/', so the property is
never folded into it.

- rule: {"string":{"minLen":"1"}}

### property

`string`

One property within a structured entry: a JSON key in an AWS or GCP
secret, a field of a Vault or OpenBao entry. Empty takes the whole value.

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
- KubernetesStigmer
