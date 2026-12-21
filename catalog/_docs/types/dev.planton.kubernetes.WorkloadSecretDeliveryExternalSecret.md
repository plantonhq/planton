# WorkloadSecretDeliveryExternalSecret

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.WorkloadSecretDeliveryExternalSecret` -- described once here; every kind that holds it links to this page.

Deliver secrets through the External Secrets Operator.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `store` | [`KubernetesExternalSecretStoreRef`](dev.planton.kubernetes.KubernetesExternalSecretStoreRef.md) | yes |  |  |
| `refreshInterval` | `string` |  | `1h` |  |

## Field Details

### store

[`KubernetesExternalSecretStoreRef`](dev.planton.kubernetes.KubernetesExternalSecretStoreRef.md) · required

The store the operator reads every secret of this workload from.

Its fields are described once, on the [KubernetesExternalSecretStoreRef](dev.planton.kubernetes.KubernetesExternalSecretStoreRef.md) page.

- rule: {"required":true}
- rule: A store is required -- choose 'secret_store' (a namespaced SecretStore in this secret's namespace) or 'cluster_secret_store' (a cluster-scoped ClusterSecretStore any namespace can read)

### refreshInterval

`string` · optional (explicit presence)

How often the operator re-reads the values (Go duration). Upstream default:
"1h". A rotated value reaches the pod's Secret within this interval; pods
read it on their next start.

- default: `1h`
- rule: {"string":{"pattern":"^([0-9]+(\\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$"}}

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
