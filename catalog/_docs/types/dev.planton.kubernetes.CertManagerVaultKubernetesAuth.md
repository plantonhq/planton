# CertManagerVaultKubernetesAuth

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerVaultKubernetesAuth` -- described once here; every kind that holds it links to this page.

Vault Kubernetes auth method: cert-manager presents a ServiceAccount token
that Vault validates against the cluster.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `role` | `string` | yes |  |  |
| `mountPath` | `string` |  | `kubernetes` |  |
| `serviceAccountName` | `string \| valueFrom` | yes |  | KubernetesServiceAccount (`status.outputs.service_account_name`) |
| `audiences` | `[]string` |  |  |  |

## Field Details

### role

`string` · required

Vault role bound to the ServiceAccount (configured on the Vault side).

- rule: {"required":true}

### mountPath

`string` · optional (explicit presence)

Mount path of the Kubernetes auth method. Defaults to "kubernetes".

- default: `kubernetes`

### serviceAccountName

`string | valueFrom` · required

ServiceAccount (in the cert-manager namespace for a ClusterIssuer; the
Issuer's namespace for an Issuer) whose token authenticates to Vault.
Accepts a literal name or a reference to a KubernetesServiceAccount.

- references: KubernetesServiceAccount (`status.outputs.service_account_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesServiceAccount, name: <that resource's name>, fieldPath: status.outputs.service_account_name}}

### audiences

`[]string`

TokenRequest audiences for the ServiceAccount token. Empty = Vault default.

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
