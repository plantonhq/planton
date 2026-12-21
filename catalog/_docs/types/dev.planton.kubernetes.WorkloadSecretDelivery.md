# WorkloadSecretDelivery

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.WorkloadSecretDelivery` -- described once here; every kind that holds it links to this page.

**WorkloadSecretDelivery** is how a workload's secrets reach its pods: as a
Kubernetes Secret the module writes, or through external-secrets from a store
the platform team runs. One choice covers the app container, every sidecar and
every init container, because they share one Secret.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `kubernetesSecret` | [`WorkloadSecretDeliveryKubernetesSecret`](dev.planton.kubernetes.WorkloadSecretDeliveryKubernetesSecret.md) |  |  |  |
| `externalSecret` | [`WorkloadSecretDeliveryExternalSecret`](dev.planton.kubernetes.WorkloadSecretDeliveryExternalSecret.md) |  |  |  |

## Field Details

### kubernetesSecret

[`WorkloadSecretDeliveryKubernetesSecret`](dev.planton.kubernetes.WorkloadSecretDeliveryKubernetesSecret.md)

The module writes each value into the workload's own Kubernetes Secret
(`<workload>-env-secrets`). The default.

Its fields are described once, on the [WorkloadSecretDeliveryKubernetesSecret](dev.planton.kubernetes.WorkloadSecretDeliveryKubernetesSecret.md) page.

### externalSecret

[`WorkloadSecretDeliveryExternalSecret`](dev.planton.kubernetes.WorkloadSecretDeliveryExternalSecret.md)

The External Secrets Operator syncs each value from a store's backend into
`<workload>-env-external`. Requires the operator on the cluster
(KubernetesExternalSecretsOperator) and a store
(KubernetesClusterSecretStore or KubernetesSecretStore).

Its fields are described once, on the [WorkloadSecretDeliveryExternalSecret](dev.planton.kubernetes.WorkloadSecretDeliveryExternalSecret.md) page.

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
