# WorkloadVolumeClaimTemplateMetadata

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.WorkloadVolumeClaimTemplateMetadata` -- described once here; every kind that holds it links to this page.

WorkloadVolumeClaimTemplateMetadata is the part of ObjectMeta the Pod API
accepts in an ephemeral volume's claim template: labels and annotations,
copied onto every claim the template creates. Kubernetes refuses every other
ObjectMeta field there ("cannot be set"), so none is offered.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `labels` | `map<string, string>` |  |  |  |
| `annotations` | `map<string, string>` |  |  |  |

## Field Details

### labels

`map<string, string>`

Labels copied onto every claim the template creates (a cost center, a
backup selector).

### annotations

`map<string, string>`

Annotations copied onto every claim the template creates (a snapshot
policy's hint, for example).

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
