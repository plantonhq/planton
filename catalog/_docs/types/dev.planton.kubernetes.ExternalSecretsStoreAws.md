# ExternalSecretsStoreAws

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ExternalSecretsStoreAws` -- described once here; every kind that holds it links to this page.

AWS Secrets Manager / SSM Parameter Store backend.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `service` | `string` |  | `SecretsManager` |  |
| `region` | `string` | yes |  |  |
| `role` | `string \| valueFrom` |  |  | AwsIamRole (`status.outputs.role_arn`) |
| `prefix` | `string` |  |  |  |
| `serviceAccountName` | `string \| valueFrom` |  |  | KubernetesServiceAccount (`status.outputs.service_account_name`) |
| `serviceAccountNamespace` | `string` |  |  |  |
| `accessKeyId` | `string` |  |  |  |
| `secretAccessKey` | `string` (sensitive) |  |  |  |

## Field Details

### service

`string` · optional (explicit presence)

Which AWS secrets service this store reads.
"SecretsManager": AWS Secrets Manager (the default posture).
"ParameterStore": SSM Parameter Store (cheaper, no automatic rotation).
"CertificateManager": ACM certificate export (niche; reads certificates).

- default: `SecretsManager`
- rule: {"string":{"in":["SecretsManager","ParameterStore","CertificateManager"]}}

### region

`string` · required

AWS region the secrets live in (e.g. "us-east-1").

- rule: {"required":true}

### role

`string | valueFrom`

IAM role to assume for the reads (full ARN) — the cross-account pattern,
and how a single identity fans out to per-store roles. Accepts a literal
ARN or a reference to an AwsIamRole resource's output.

- references: AwsIamRole (`status.outputs.role_arn`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: AwsIamRole, name: <that resource's name>, fieldPath: status.outputs.role_arn}}

### prefix

`string`

Prefix prepended to every key this store fetches (e.g. "prod/") —
scopes the store to a subtree of the secrets namespace.

### serviceAccountName

`string | valueFrom`

Keyless auth: ServiceAccount whose IRSA binding authorizes the reads.
Accepts a literal name or a reference to a KubernetesServiceAccount
resource's output. Leave everything empty for the operator's ambient
identity.

- references: KubernetesServiceAccount (`status.outputs.service_account_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesServiceAccount, name: <that resource's name>, fieldPath: status.outputs.service_account_name}}

### serviceAccountNamespace

`string`

Namespace of service_account_name. Required on a ClusterSecretStore
(cluster scope has no home namespace to default to); on a SecretStore
it defaults to the store's own namespace.

### accessKeyId

`string`

Static AWS access key ID. Prefer keyless — set static keys only when no
cloud identity federation exists. Both halves must be set together; the
modules materialize them as a Kubernetes Secret the store references.

### secretAccessKey

`string` · sensitive

Static AWS secret access key (the secret half of the key pair).

## Validation Rules

- `esostore.aws.static_keys_paired`: access_key_id and secret_access_key form one credential — set both or neither
- `esostore.aws.one_auth_mode`: Choose ONE authentication mode: a ServiceAccount reference (keyless) or static access keys — not both

## Used By

- KubernetesClusterSecretStore
- KubernetesSecretStore
