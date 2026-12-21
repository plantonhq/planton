# CertManagerCloudflareApiKey

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerCloudflareApiKey` -- described once here; every kind that holds it links to this page.

Cloudflare legacy global API key credential.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `email` | `string` | yes |  |  |
| `key` | `string` (sensitive) | yes |  |  |

## Field Details

### email

`string` · required

Cloudflare account email the key belongs to.

- rule: {"required":true}

### key

`string` · required · sensitive

The global API key value. Materialized as a Kubernetes Secret by the module.

- rule: {"required":true}

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
