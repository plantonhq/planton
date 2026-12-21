# CertManagerAzureManagedIdentity

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerAzureManagedIdentity` -- described once here; every kind that holds it links to this page.

User-assigned managed identity selector for Azure DNS.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `clientId` | `string` |  |  |  |
| `resourceId` | `string` |  |  |  |

## Field Details

### clientId

`string`

Client ID (GUID) of the user-assigned managed identity.

### resourceId

`string`

Full Azure resource ID of the user-assigned managed identity.

## Validation Rules

- `azure_mi.one_selector`: Select the managed identity by exactly one of client_id or resource_id

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
