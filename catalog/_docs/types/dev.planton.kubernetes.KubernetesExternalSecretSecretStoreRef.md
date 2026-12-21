# KubernetesExternalSecretSecretStoreRef

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesExternalSecretSecretStoreRef` -- described once here; every kind that holds it links to this page.

Reference to a namespaced SecretStore.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string \| valueFrom` | yes |  | KubernetesSecretStore (`status.outputs.store_name`) |

## Field Details

### name

`string | valueFrom` · required

SecretStore name. Accepts a literal name or a reference to a
KubernetesSecretStore resource.

- references: KubernetesSecretStore (`status.outputs.store_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecretStore, name: <that resource's name>, fieldPath: status.outputs.store_name}}

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesExternalSecret
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
