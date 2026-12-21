# KubernetesExternalSecretStoreRef

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesExternalSecretStoreRef` -- described once here; every kind that holds it links to this page.

Selects the store a secret syncs from: a namespaced SecretStore (in the
secret's own namespace) or a cluster-scoped ClusterSecretStore.
The grain is the arm, so every reader -- the reference picker, the
dependency graph, the modules -- knows which store kind a literal name or
a reference means.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `secretStore` | [`KubernetesExternalSecretSecretStoreRef`](dev.planton.kubernetes.KubernetesExternalSecretSecretStoreRef.md) |  |  |  |
| `clusterSecretStore` | [`KubernetesExternalSecretClusterSecretStoreRef`](dev.planton.kubernetes.KubernetesExternalSecretClusterSecretStoreRef.md) |  |  |  |

## Field Details

### secretStore

[`KubernetesExternalSecretSecretStoreRef`](dev.planton.kubernetes.KubernetesExternalSecretSecretStoreRef.md)

A namespaced SecretStore in this secret's namespace, by name.

Its fields are described once, on the [KubernetesExternalSecretSecretStoreRef](dev.planton.kubernetes.KubernetesExternalSecretSecretStoreRef.md) page.

### clusterSecretStore

[`KubernetesExternalSecretClusterSecretStoreRef`](dev.planton.kubernetes.KubernetesExternalSecretClusterSecretStoreRef.md)

A cluster-scoped ClusterSecretStore, by name.

Its fields are described once, on the [KubernetesExternalSecretClusterSecretStoreRef](dev.planton.kubernetes.KubernetesExternalSecretClusterSecretStoreRef.md) page.

## Validation Rules

- `store_ref.one_required`: A store is required -- choose 'secret_store' (a namespaced SecretStore in this secret's namespace) or 'cluster_secret_store' (a cluster-scoped ClusterSecretStore any namespace can read)

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesExternalSecret
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
