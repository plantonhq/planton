# CertManagerCloudflareApiToken

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerCloudflareApiToken` -- described once here; every kind that holds it links to this page.

Cloudflare scoped API token credential.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `token` | `string` (sensitive) | yes |  |  |

## Field Details

### token

`string` · required · sensitive

The API token value. Materialized as a Kubernetes Secret by the module.

- rule: {"required":true}

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
