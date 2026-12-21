# ExternalSecretsStoreConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ExternalSecretsStoreConfig` -- described once here; every kind that holds it links to this page.

Shared configuration for External Secrets Operator (ESO) secret stores.

Upstream gives SecretStore (namespaced) and ClusterSecretStore
(cluster-scoped) an IDENTICAL spec — one provider connection plus common
tuning. KubernetesSecretStore and KubernetesClusterSecretStore therefore
share this one message: the two kinds differ only in scope (and the
cluster kind's namespace conditions), and their IaC modules render the
same config through one shared builder — drift between the twins is
structurally impossible.

AUTHENTICATION MODEL (per backend, uniform):
  1. Keyless via a referenced ServiceAccount (the production posture):
     the store names a ServiceAccount whose cloud identity binding (IRSA /
     GKE Workload Identity / AKS Workload Identity — see
     KubernetesServiceAccount) authorizes the read. ESO exchanges that
     ServiceAccount's token with the cloud, so different stores can carry
     DIFFERENT identities — the multi-team posture.
  2. Keyless via the operator's ambient identity: leave the auth block
     empty entirely; the controller's own ServiceAccount identity (see
     KubernetesExternalSecretsOperator.workload_identity) or node identity
     is used.
  3. Declared static credentials (the fallback for hosts with no cloud
     identity federation): sensitive values declared in the spec are
     materialized by the IaC modules as a deterministically-named
     Kubernetes Secret ("<metadata.name>-credentials" in the store's
     secrets namespace), and the store's CR references that Secret. The
     credential never appears inside the CR itself.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `aws` | [`ExternalSecretsStoreAws`](dev.planton.kubernetes.ExternalSecretsStoreAws.md) |  |  |  |
| `gcpSecretManager` | [`ExternalSecretsStoreGcp`](dev.planton.kubernetes.ExternalSecretsStoreGcp.md) |  |  |  |
| `azureKeyVault` | [`ExternalSecretsStoreAzure`](dev.planton.kubernetes.ExternalSecretsStoreAzure.md) |  |  |  |
| `vault` | [`ExternalSecretsStoreVault`](dev.planton.kubernetes.ExternalSecretsStoreVault.md) |  |  |  |
| `kubernetes` | [`ExternalSecretsStoreKubernetes`](dev.planton.kubernetes.ExternalSecretsStoreKubernetes.md) |  |  |  |
| `fake` | [`ExternalSecretsStoreFake`](dev.planton.kubernetes.ExternalSecretsStoreFake.md) |  |  |  |
| `controllerClass` | `string` |  |  |  |
| `refreshInterval` | `string` |  |  |  |
| `retry` | [`ExternalSecretsStoreRetry`](dev.planton.kubernetes.ExternalSecretsStoreRetry.md) |  |  |  |

## Field Details

### aws

[`ExternalSecretsStoreAws`](dev.planton.kubernetes.ExternalSecretsStoreAws.md)

AWS Secrets Manager / SSM Parameter Store.

Its fields are described once, on the [ExternalSecretsStoreAws](dev.planton.kubernetes.ExternalSecretsStoreAws.md) page.

- rule: access_key_id and secret_access_key form one credential — set both or neither
- rule: Choose ONE authentication mode: a ServiceAccount reference (keyless) or static access keys — not both

### gcpSecretManager

[`ExternalSecretsStoreGcp`](dev.planton.kubernetes.ExternalSecretsStoreGcp.md)

GCP Secret Manager.

Its fields are described once, on the [ExternalSecretsStoreGcp](dev.planton.kubernetes.ExternalSecretsStoreGcp.md) page.

- rule: Choose ONE authentication mode: a ServiceAccount reference (keyless) or a service-account key — not both

### azureKeyVault

[`ExternalSecretsStoreAzure`](dev.planton.kubernetes.ExternalSecretsStoreAzure.md)

Azure Key Vault.

Its fields are described once, on the [ExternalSecretsStoreAzure](dev.planton.kubernetes.ExternalSecretsStoreAzure.md) page.

- rule: client_id and client_secret form one service-principal credential — set both or neither
- rule: ServicePrincipal auth needs tenant_id, client_id, and client_secret

### vault

[`ExternalSecretsStoreVault`](dev.planton.kubernetes.ExternalSecretsStoreVault.md)

HashiCorp Vault or OpenBao KV engine (OpenBao speaks the Vault API —
point `server` at the OpenBao endpoint).

Its fields are described once, on the [ExternalSecretsStoreVault](dev.planton.kubernetes.ExternalSecretsStoreVault.md) page.

- rule: Select how ESO authenticates to Vault/OpenBao — set exactly one of token, app_role, or kubernetes

### kubernetes

[`ExternalSecretsStoreKubernetes`](dev.planton.kubernetes.ExternalSecretsStoreKubernetes.md)

Another Kubernetes cluster's Secrets as the backend — the
cluster-to-cluster sync arm.

Its fields are described once, on the [ExternalSecretsStoreKubernetes](dev.planton.kubernetes.ExternalSecretsStoreKubernetes.md) page.

- rule: Choose ONE authentication mode: a bearer token or a ServiceAccount reference — not both

### fake

[`ExternalSecretsStoreFake`](dev.planton.kubernetes.ExternalSecretsStoreFake.md)

ESO's built-in fake backend: serves the literal key/value entries
declared below. For pipelines, tests, and evaluating the sync
machinery without any external account; never for real secrets.

Its fields are described once, on the [ExternalSecretsStoreFake](dev.planton.kubernetes.ExternalSecretsStoreFake.md) page.

### controllerClass

`string`

Only the operator installation whose controller_class matches reconciles
this store — the sharding knob. Empty = the default operator.

### refreshInterval

`string`

How often ESO re-validates the store connection (Go duration, e.g.
"5m"). Empty = upstream default.

- rule: {"string":{"pattern":"^$|^([0-9]+(\\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$"}}

### retry

[`ExternalSecretsStoreRetry`](dev.planton.kubernetes.ExternalSecretsStoreRetry.md)

Retry posture for failed backend reads.

Its fields are described once, on the [ExternalSecretsStoreRetry](dev.planton.kubernetes.ExternalSecretsStoreRetry.md) page.

## Validation Rules

- `esostore.backend_required`: Select the secret backend this store connects to — set exactly one of aws, gcp_secret_manager, azure_key_vault, vault, kubernetes, or fake

## Used By

- KubernetesClusterSecretStore
- KubernetesSecretStore
