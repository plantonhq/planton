# CertManagerAcmeDns01Solver

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerAcmeDns01Solver` -- described once here; every kind that holds it links to this page.

DNS-01 solver: publish the challenge as a DNS TXT record. Exactly one DNS
provider per solver; use multiple solvers with selectors when different
zones live in different providers. Providers that authenticate ambiently
(Route53 via EKS IRSA, Cloud DNS via GKE Workload Identity, Azure DNS via
AKS Workload Identity) inherit the identity configured on the
KubernetesCertManager controller's ServiceAccount — leave their static
credential fields empty for keyless operation.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `cnameStrategy` | `string` |  |  |  |
| `cloudflare` | [`CertManagerDns01Cloudflare`](dev.planton.kubernetes.CertManagerDns01Cloudflare.md) |  |  |  |
| `route53` | [`CertManagerDns01Route53`](dev.planton.kubernetes.CertManagerDns01Route53.md) |  |  |  |
| `azureDns` | [`CertManagerDns01AzureDns`](dev.planton.kubernetes.CertManagerDns01AzureDns.md) |  |  |  |
| `gcpCloudDns` | [`CertManagerDns01GcpCloudDns`](dev.planton.kubernetes.CertManagerDns01GcpCloudDns.md) |  |  |  |
| `digitalocean` | [`CertManagerDns01DigitalOcean`](dev.planton.kubernetes.CertManagerDns01DigitalOcean.md) |  |  |  |
| `rfc2136` | [`CertManagerDns01Rfc2136`](dev.planton.kubernetes.CertManagerDns01Rfc2136.md) |  |  |  |
| `acmeDns` | [`CertManagerDns01AcmeDns`](dev.planton.kubernetes.CertManagerDns01AcmeDns.md) |  |  |  |
| `akamai` | [`CertManagerDns01Akamai`](dev.planton.kubernetes.CertManagerDns01Akamai.md) |  |  |  |
| `webhook` | [`CertManagerDns01Webhook`](dev.planton.kubernetes.CertManagerDns01Webhook.md) |  |  |  |

## Field Details

### cnameStrategy

`string` · optional (explicit presence)

How cert-manager follows CNAME records when locating the TXT record
zone: "none" (default — set the record where the name lives) or "follow"
(chase CNAMEs to the canonical zone; the pattern for delegated
_acme-challenge subdomains).

- rule: cname_strategy must be 'none' or 'follow'

### cloudflare

[`CertManagerDns01Cloudflare`](dev.planton.kubernetes.CertManagerDns01Cloudflare.md)

Its fields are described once, on the [CertManagerDns01Cloudflare](dev.planton.kubernetes.CertManagerDns01Cloudflare.md) page.

- rule: Cloudflare needs exactly one credential — api_token (recommended: scoped to the zone) or the legacy api_key + email pair

### route53

[`CertManagerDns01Route53`](dev.planton.kubernetes.CertManagerDns01Route53.md)

Its fields are described once, on the [CertManagerDns01Route53](dev.planton.kubernetes.CertManagerDns01Route53.md) page.

- rule: Configure at most one Route53 authentication path — static_credentials or service_account; leave both empty for ambient (IRSA on the cert-manager controller) authentication

### azureDns

[`CertManagerDns01AzureDns`](dev.planton.kubernetes.CertManagerDns01AzureDns.md)

Its fields are described once, on the [CertManagerDns01AzureDns](dev.planton.kubernetes.CertManagerDns01AzureDns.md) page.

- rule: Service-principal authentication needs client_id, client_secret, and tenant_id together; leave all three empty for keyless (workload identity / managed identity) authentication
- rule: Configure either service-principal credentials or managed_identity, not both

### gcpCloudDns

[`CertManagerDns01GcpCloudDns`](dev.planton.kubernetes.CertManagerDns01GcpCloudDns.md)

Its fields are described once, on the [CertManagerDns01GcpCloudDns](dev.planton.kubernetes.CertManagerDns01GcpCloudDns.md) page.

### digitalocean

[`CertManagerDns01DigitalOcean`](dev.planton.kubernetes.CertManagerDns01DigitalOcean.md)

Its fields are described once, on the [CertManagerDns01DigitalOcean](dev.planton.kubernetes.CertManagerDns01DigitalOcean.md) page.

### rfc2136

[`CertManagerDns01Rfc2136`](dev.planton.kubernetes.CertManagerDns01Rfc2136.md)

Its fields are described once, on the [CertManagerDns01Rfc2136](dev.planton.kubernetes.CertManagerDns01Rfc2136.md) page.

- rule: tsig_key_name and tsig_secret must be set together (both or neither) — a TSIG key name without its secret (or vice versa) cannot authenticate updates

### acmeDns

[`CertManagerDns01AcmeDns`](dev.planton.kubernetes.CertManagerDns01AcmeDns.md)

Its fields are described once, on the [CertManagerDns01AcmeDns](dev.planton.kubernetes.CertManagerDns01AcmeDns.md) page.

### akamai

[`CertManagerDns01Akamai`](dev.planton.kubernetes.CertManagerDns01Akamai.md)

Its fields are described once, on the [CertManagerDns01Akamai](dev.planton.kubernetes.CertManagerDns01Akamai.md) page.

### webhook

[`CertManagerDns01Webhook`](dev.planton.kubernetes.CertManagerDns01Webhook.md)

Its fields are described once, on the [CertManagerDns01Webhook](dev.planton.kubernetes.CertManagerDns01Webhook.md) page.

## Validation Rules

- `dns01.provider_required`: dns01 must configure exactly one DNS provider (cloudflare, route53, azure_dns, gcp_cloud_dns, digitalocean, rfc2136, acme_dns, akamai, or webhook for third-party solvers)

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
