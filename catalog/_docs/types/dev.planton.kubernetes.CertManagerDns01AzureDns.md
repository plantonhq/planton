# CertManagerDns01AzureDns

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerDns01AzureDns` -- described once here; every kind that holds it links to this page.

Azure DNS DNS-01. Keyless paths: leave client_secret empty and either set
managed_identity (per-issuer identity) or configure AKS Workload Identity
on the KubernetesCertManager controller. Static path: service principal
client_id + client_secret + tenant_id.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `subscriptionId` | `string` | yes |  |  |
| `resourceGroupName` | `string` | yes |  |  |
| `hostedZoneName` | `string` |  |  |  |
| `zoneType` | `string` |  |  |  |
| `environment` | `string` |  |  |  |
| `clientId` | `string` |  |  |  |
| `clientSecret` | `string` (sensitive) |  |  |  |
| `tenantId` | `string` |  |  |  |
| `managedIdentity` | [`CertManagerAzureManagedIdentity`](dev.planton.kubernetes.CertManagerAzureManagedIdentity.md) |  |  |  |

## Field Details

### subscriptionId

`string` · required

Azure subscription ID containing the DNS zone.

- rule: {"required":true}

### resourceGroupName

`string` · required

Resource group containing the DNS zone.

- rule: {"required":true}

### hostedZoneName

`string`

DNS zone name (e.g. "example.com"). Optional: when empty, cert-manager
discovers the zone from the record name.

### zoneType

`string` · optional (explicit presence)

"public" (default) or "private" — which zone type to manage.

- rule: zone_type must be 'public' or 'private'

### environment

`string` · optional (explicit presence)

Azure cloud environment. Default: the public cloud.

- rule: environment must be one of AzurePublicCloud, AzureChinaCloud, AzureGermanCloud, AzureUSGovernmentCloud

### clientId

`string`

Service principal (static) auth: the app registration's client ID.
Requires client_secret and tenant_id.

### clientSecret

`string` · sensitive

Service principal client secret. Materialized as a Kubernetes Secret by
the module. Leave empty for keyless (workload identity) auth.

### tenantId

`string`

Entra tenant ID for service principal auth.

### managedIdentity

[`CertManagerAzureManagedIdentity`](dev.planton.kubernetes.CertManagerAzureManagedIdentity.md)

Per-issuer managed identity (keyless): use this user-assigned managed
identity instead of the controller's ambient identity. Set client_id OR
resource_id of the identity.

Its fields are described once, on the [CertManagerAzureManagedIdentity](dev.planton.kubernetes.CertManagerAzureManagedIdentity.md) page.

- rule: Select the managed identity by exactly one of client_id or resource_id

## Validation Rules

- `azure_dns.sp_triplet`: Service-principal authentication needs client_id, client_secret, and tenant_id together; leave all three empty for keyless (workload identity / managed identity) authentication
- `azure_dns.sp_xor_mi`: Configure either service-principal credentials or managed_identity, not both

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
