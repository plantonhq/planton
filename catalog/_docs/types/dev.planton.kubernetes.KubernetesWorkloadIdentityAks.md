# KubernetesWorkloadIdentityAks

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesWorkloadIdentityAks` -- described once here; every kind that holds it links to this page.

KubernetesWorkloadIdentityAks binds a Kubernetes ServiceAccount to an Azure
user-assigned managed identity (or Entra app registration) via Azure AD Workload
Identity. The Azure side must carry a federated identity credential for subject
"system:serviceaccount:<namespace>:<ksa-name>" against the cluster's OIDC issuer.
Note: pods that use the identity must ALSO carry the
`azure.workload.identity/use: "true"` pod label — that half lives on the workload,
not the ServiceAccount, and is documented per kind.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `clientId` | `string \| valueFrom` | yes |  | AzureUserAssignedIdentity (`status.outputs.client_id`) |
| `tenantId` | `string` |  |  |  |

## Field Details

### clientId

`string | valueFrom` · required

Client ID (GUID) of the user-assigned managed identity or Entra application.
Applied as the `azure.workload.identity/client-id` annotation. Accepts a literal
GUID or a reference to an AzureUserAssignedIdentity resource's output.

- references: AzureUserAssignedIdentity (`status.outputs.client_id`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: AzureUserAssignedIdentity, name: <that resource's name>, fieldPath: status.outputs.client_id}}

### tenantId

`string` · optional (explicit presence)

Entra tenant ID (GUID). Optional: only needed for cross-tenant scenarios; when
omitted the azure-workload-identity webhook uses its default tenant. Applied as
the `azure.workload.identity/tenant-id` annotation when set. A secret store that
signs in as this ServiceAccount then leaves its own tenant empty: external-secrets
refuses a tenant named on both the store and the ServiceAccount.

- rule: {"string":{"uuid":true}}

## Used By

- KubernetesCertManager
- KubernetesExternalDns
- KubernetesExternalSecretsOperator
- KubernetesLangfuse
- KubernetesOpenBao
- KubernetesPerconaMongoOperator
- KubernetesPostgres
- KubernetesServiceAccount
