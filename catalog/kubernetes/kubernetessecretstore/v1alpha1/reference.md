# KubernetesSecretStore

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `kubernetes.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

**KubernetesSecretStoreSpec** creates a NAMESPACED External Secrets
Operator store — one backend connection (AWS Secrets Manager, GCP Secret
Manager, Azure Key Vault, Vault/OpenBao, ...) that only ExternalSecret
resources in the SAME namespace may sync from. The SecretStore is named
after `metadata.name`; ExternalSecrets in the namespace reference it by
that name (kind SecretStore, the upstream default).

Use the namespaced grain for a connection that belongs to ONE
namespace/team — its credential Secrets live in that namespace and its
blast radius ends at the namespace boundary. Use
KubernetesClusterSecretStore for platform-wide backends every team
shares. Requires the External Secrets Operator on the cluster
(KubernetesExternalSecretsOperator).

## Example

```yaml
# Full-surface offline-proof manifest: exercises the Vault/OpenBao backend
# with AppRole auth (the declared-credential materialization path), KV
# engine addressing, namespace + CA trust, and the common store tuning — so
# the offline tofu plan and pulumi preview proofs cover the credential arm
# the live fake-backend lane excludes. Placeholder values; never applied to
# a real cluster.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesSecretStore
metadata:
  name: hack-secret-store
spec:
  namespace:
    value: team-a
  config:
    vault:
      server: https://openbao.example.internal:8200
      path: secret
      version: v2
      namespace: platform
      caBundle: hack-placeholder-pem
      appRole:
        path: approle
        roleId: hack-role-id
        secretId: hack-placeholder-secret-id
    refreshInterval: 5m
    retry:
      maxRetries: 3
      retryInterval: 10s
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.namespace` | `string \| valueFrom` | yes |  | KubernetesNamespace (`spec.name`) |
| `spec.config` | [`ExternalSecretsStoreConfig`](../../../_docs/types/dev.planton.kubernetes.ExternalSecretsStoreConfig.md) | yes |  |  |

## Field Details

### spec.namespace

`string | valueFrom` · required

Namespace the SecretStore lives in — also where credential Secrets this
store declares (static keys, tokens) are materialized, and the only
namespace whose ExternalSecrets can use it. Accepts a literal namespace
name or a reference to a KubernetesNamespace resource.

- references: KubernetesNamespace (`spec.name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesNamespace, name: <that resource's name>, fieldPath: spec.name}}

### spec.config

[`ExternalSecretsStoreConfig`](../../../_docs/types/dev.planton.kubernetes.ExternalSecretsStoreConfig.md) · required

The backend connection and its configuration — which external system
holds the secrets and how ESO authenticates to it. Identical surface to
KubernetesClusterSecretStore: the grain (who may sync from it) is the
only difference between the two kinds.

Its fields are described once, on the [ExternalSecretsStoreConfig](../../../_docs/types/dev.planton.kubernetes.ExternalSecretsStoreConfig.md) page.

- rule: {"required":true}
- rule: Select the secret backend this store connects to — set exactly one of aws, gcp_secret_manager, azure_key_vault, vault, kubernetes, or fake

## Outputs

Reference an output from another manifest as `valueFrom: {kind: KubernetesSecretStore, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.store_name` | `string` | Name of the created SecretStore (equals metadata.name). Use it in an ExternalSecret's secretStoreRef.name (kind SecretStore) in the same namespace. |
| `status.outputs.namespace` | `string` | Namespace the SecretStore (and its credential Secrets) live in. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.namespace` | KubernetesNamespace | `spec.name` |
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
| KubernetesCronJob | `spec.jobTemplate.pod.secretDelivery.externalSecret.store.secretStore.name` | `status.outputs.store_name` |
| KubernetesDaemonSet | `spec.pod.secretDelivery.externalSecret.store.secretStore.name` | `status.outputs.store_name` |
| KubernetesDeployment | `spec.pod.secretDelivery.externalSecret.store.secretStore.name` | `status.outputs.store_name` |
| KubernetesExternalSecret | `spec.storeRef.secretStore.name` | `status.outputs.store_name` |
| KubernetesFlagd | `spec.pod.secretDelivery.externalSecret.store.secretStore.name` | `status.outputs.store_name` |
| KubernetesJob | `spec.pod.secretDelivery.externalSecret.store.secretStore.name` | `status.outputs.store_name` |
| KubernetesStatefulSet | `spec.pod.secretDelivery.externalSecret.store.secretStore.name` | `status.outputs.store_name` |

## See Also

- [Overview](../README.md)
