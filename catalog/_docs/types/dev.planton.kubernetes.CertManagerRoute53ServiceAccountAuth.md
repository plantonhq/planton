# CertManagerRoute53ServiceAccountAuth

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerRoute53ServiceAccountAuth` -- described once here; every kind that holds it links to this page.

Per-issuer ServiceAccount (IRSA) authentication for Route53.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `serviceAccountName` | `string \| valueFrom` | yes |  | KubernetesServiceAccount (`status.outputs.service_account_name`) |
| `audiences` | `[]string` |  |  |  |

## Field Details

### serviceAccountName

`string | valueFrom` · required

Name of the ServiceAccount (in the cert-manager namespace) whose token
is exchanged for AWS credentials. Accepts a literal name or a reference
to a KubernetesServiceAccount resource.

- references: KubernetesServiceAccount (`status.outputs.service_account_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesServiceAccount, name: <that resource's name>, fieldPath: status.outputs.service_account_name}}

### audiences

`[]string`

TokenRequest audiences for the projected token. Empty = cert-manager's
default audience set.

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
