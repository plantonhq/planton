# KubernetesClusterSecretStore

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesClusterSecretStoreSpec** creates a CLUSTER-scoped External
Secrets Operator store — one backend connection (AWS Secrets Manager, GCP
Secret Manager, Azure Key Vault, Vault/OpenBao, ...) that ExternalSecret
resources in ANY namespace may sync from. The ClusterSecretStore is named
after `metadata.name`; ExternalSecrets reference it by that name with
kind ClusterSecretStore.

Use the cluster grain for platform-wide backends every team shares
(optionally fenced with `conditions`); use KubernetesSecretStore for a
connection that belongs to ONE namespace/team. Requires the External
Secrets Operator on the cluster (KubernetesExternalSecretsOperator).

## Example

```yaml
# Full-surface offline-proof manifest: exercises the AWS backend with
# static keys (the declared-credential materialization path), assume-role
# and prefix scoping, the namespace fence in all three modes, and the
# common store tuning — so the offline tofu plan and pulumi preview proofs
# cover the credential-secret arm the live fake-backend lane excludes.
# Placeholder values; never applied to a real cluster.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesClusterSecretStore
metadata:
  name: hack-cluster-secret-store
spec:
  secretsNamespace:
    value: external-secrets
  config:
    aws:
      service: SecretsManager
      region: us-east-1
      role:
        value: arn:aws:iam::123456789012:role/secrets-reader
      prefix: prod/
      accessKeyId: AKIAHACKPLACEHOLDER
      secretAccessKey: hack-placeholder-secret-key
    controllerClass: platform
    refreshInterval: 5m
    retry:
      maxRetries: 5
      retryInterval: 10s
  conditions:
    - namespaces:
        - team-a
        - team-b
    - namespaceLabelSelector:
        env: prod
    - namespaceRegexes:
        - "^app-.*"
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.secretsNamespace` | `string \| valueFrom` | yes |  | KubernetesExternalSecretsOperator (`status.outputs.namespace`) |
| `spec.config` | [`ExternalSecretsStoreConfig`](../../../_docs/types/dev.planton.kubernetes.ExternalSecretsStoreConfig.md) | yes |  |  |
| `spec.conditions` | `[]KubernetesClusterSecretStoreCondition` |  |  |  |
| `spec.conditions[].namespaces` | `[]string` |  |  |  |
| `spec.conditions[].namespaceLabelSelector` | `map<string, string>` |  |  |  |
| `spec.conditions[].namespaceRegexes` | `[]string` |  |  |  |

## Field Details

### spec.secretsNamespace

`string | valueFrom` · required

Namespace where credential Secrets this store declares (static keys,
tokens) are materialized — cluster-scoped stores read their referenced
Secrets from an explicit namespace, and the operator's install namespace
is the convention. Accepts a literal namespace name or a reference to a
KubernetesExternalSecretsOperator resource's output.

- references: KubernetesExternalSecretsOperator (`status.outputs.namespace`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesExternalSecretsOperator, name: <that resource's name>, fieldPath: status.outputs.namespace}}

### spec.config

[`ExternalSecretsStoreConfig`](../../../_docs/types/dev.planton.kubernetes.ExternalSecretsStoreConfig.md) · required

The backend connection and its configuration — which external system
holds the secrets and how ESO authenticates to it.

Its fields are described once, on the [ExternalSecretsStoreConfig](../../../_docs/types/dev.planton.kubernetes.ExternalSecretsStoreConfig.md) page.

- rule: {"required":true}
- rule: Select the secret backend this store connects to — set exactly one of aws, gcp_secret_manager, azure_key_vault, vault, kubernetes, or fake

### spec.conditions

`[]KubernetesClusterSecretStoreCondition`

Restrict WHICH namespaces may sync from this store. Every ExternalSecret
in a namespace matching ANY condition is allowed; with no conditions,
every namespace is. The multi-tenancy fence: a store holding production
credentials should not be readable from every dev namespace.

- rule: A condition must select something — set namespaces, namespace_label_selector, or namespace_regexes

### spec.conditions[].namespaces

`[]string`

Allow namespaces by exact name.

- rule: {"repeated":{"items":{"string":{"pattern":"^[a-z0-9]([-a-z0-9]*[a-z0-9])?$"}}}}

### spec.conditions[].namespaceLabelSelector

`map<string, string>`

Allow namespaces whose labels match this selector.

### spec.conditions[].namespaceRegexes

`[]string`

Allow namespaces whose NAME matches any of these regular expressions
(e.g. "^team-a-.*").

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesClusterSecretStore, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.store_name` | `string` | Name of the created ClusterSecretStore (equals metadata.name). Use it in an ExternalSecret's secretStoreRef.name with kind ClusterSecretStore. |
| `status.outputs.secrets_namespace` | `string` | Namespace where credential Secrets for this store were materialized. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.secretsNamespace` | KubernetesExternalSecretsOperator | `status.outputs.namespace` |
| `spec.config.aws.role` | AwsIamRole | `status.outputs.role_arn` |
| `spec.config.aws.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.config.gcpSecretManager.projectId` | GcpProject | `status.outputs.project_id` |
| `spec.config.gcpSecretManager.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.config.azureKeyVault.vaultUrl` | AzureKeyVault | `status.outputs.vault_uri` |
| `spec.config.azureKeyVault.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.config.vault.kubernetes.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.config.kubernetes.serviceAccountName` | KubernetesServiceAccount | `status.outputs.service_account_name` |

## Referenced By

Fields on other kinds that can point at this resource:

| Kind | Field | Reads |
|---|---|---|
| KubernetesCronJob | `spec.jobTemplate.pod.secretDelivery.externalSecret.store.clusterSecretStore.name` | `status.outputs.store_name` |
| KubernetesDaemonSet | `spec.pod.secretDelivery.externalSecret.store.clusterSecretStore.name` | `status.outputs.store_name` |
| KubernetesDeployment | `spec.pod.secretDelivery.externalSecret.store.clusterSecretStore.name` | `status.outputs.store_name` |
| KubernetesExternalSecret | `spec.storeRef.clusterSecretStore.name` | `status.outputs.store_name` |
| KubernetesFlagd | `spec.pod.secretDelivery.externalSecret.store.clusterSecretStore.name` | `status.outputs.store_name` |
| KubernetesJob | `spec.pod.secretDelivery.externalSecret.store.clusterSecretStore.name` | `status.outputs.store_name` |
| KubernetesStatefulSet | `spec.pod.secretDelivery.externalSecret.store.clusterSecretStore.name` | `status.outputs.store_name` |

## See Also

- [Overview](../README.md)
