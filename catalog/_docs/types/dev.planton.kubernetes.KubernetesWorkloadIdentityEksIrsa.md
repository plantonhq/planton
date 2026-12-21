# KubernetesWorkloadIdentityEksIrsa

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesWorkloadIdentityEksIrsa` -- described once here; every kind that holds it links to this page.

KubernetesWorkloadIdentityEksIrsa binds a Kubernetes ServiceAccount to an AWS IAM
role via IRSA. The IAM role's trust policy must trust the cluster's OIDC provider
with a condition on "system:serviceaccount:<namespace>:<ksa-name>".

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `roleArn` | `string \| valueFrom` | yes |  | AwsIamRole (`status.outputs.role_arn`) |

## Field Details

### roleArn

`string | valueFrom` · required

AWS IAM role ARN, e.g. "arn:aws:iam::123456789012:role/dns-manager".
Applied as the `eks.amazonaws.com/role-arn` annotation. Accepts a literal ARN
or a reference to an AwsIamRole resource's output.

- references: AwsIamRole (`status.outputs.role_arn`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: AwsIamRole, name: <that resource's name>, fieldPath: status.outputs.role_arn}}

## Used By

- KubernetesCertManager
- KubernetesExternalDns
- KubernetesExternalSecretsOperator
- KubernetesLangfuse
- KubernetesOpenBao
- KubernetesPerconaMongoOperator
- KubernetesPostgres
- KubernetesServiceAccount
