# CertManagerDns01Cloudflare

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerDns01Cloudflare` -- described once here; every kind that holds it links to this page.

Cloudflare DNS-01. Prefer a scoped API TOKEN (Zone:Read + DNS:Edit on the
target zones) over the legacy account-wide API key.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `apiToken` | [`CertManagerCloudflareApiToken`](dev.planton.kubernetes.CertManagerCloudflareApiToken.md) |  |  |  |
| `apiKey` | [`CertManagerCloudflareApiKey`](dev.planton.kubernetes.CertManagerCloudflareApiKey.md) |  |  |  |

## Field Details

### apiToken

[`CertManagerCloudflareApiToken`](dev.planton.kubernetes.CertManagerCloudflareApiToken.md)

Scoped API token (recommended). Created in the Cloudflare dashboard
with Zone:Zone:Read and Zone:DNS:Edit on the zones this issuer manages.

Its fields are described once, on the [CertManagerCloudflareApiToken](dev.planton.kubernetes.CertManagerCloudflareApiToken.md) page.

### apiKey

[`CertManagerCloudflareApiKey`](dev.planton.kubernetes.CertManagerCloudflareApiKey.md)

Legacy global API key — account-wide power; use only where tokens are
unavailable. Requires the account email alongside.

Its fields are described once, on the [CertManagerCloudflareApiKey](dev.planton.kubernetes.CertManagerCloudflareApiKey.md) page.

## Validation Rules

- `cloudflare.credential_required`: Cloudflare needs exactly one credential — api_token (recommended: scoped to the zone) or the legacy api_key + email pair

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
