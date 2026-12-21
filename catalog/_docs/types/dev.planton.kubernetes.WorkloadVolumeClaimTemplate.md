# WorkloadVolumeClaimTemplate

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.WorkloadVolumeClaimTemplate` -- described once here; every kind that holds it links to this page.

WorkloadVolumeClaimTemplate is used to produce PersistentVolumeClaim objects
as part of an ephemeral volume.

Faithful to upstream core/v1 PersistentVolumeClaimTemplate.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `metadata` | [`WorkloadVolumeClaimTemplateMetadata`](dev.planton.kubernetes.WorkloadVolumeClaimTemplateMetadata.md) |  |  |  |
| `spec` | [`KubernetesCoreV1ApiPersistentVolumeClaimSpec`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md) | yes |  |  |

## Field Details

### metadata

[`WorkloadVolumeClaimTemplateMetadata`](dev.planton.kubernetes.WorkloadVolumeClaimTemplateMetadata.md)

May contain labels and annotations that will be copied into the PVC when
creating it. No other fields are allowed and will be rejected during
validation.

Its fields are described once, on the [WorkloadVolumeClaimTemplateMetadata](dev.planton.kubernetes.WorkloadVolumeClaimTemplateMetadata.md) page.

### spec

[`KubernetesCoreV1ApiPersistentVolumeClaimSpec`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md) · required

The specification for the PersistentVolumeClaim. The entire content is
copied unchanged into the PVC that gets created from this template. The
same fields as in a PersistentVolumeClaim are also valid here.

Its fields are described once, on the [KubernetesCoreV1ApiPersistentVolumeClaimSpec](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md) page.

- rule: {"required":true}

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
