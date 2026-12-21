# KubernetesCoreV1ApiPersistentVolumeClaimTemplate

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimTemplate` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPersistentVolumeClaimTemplate is used to produce
PersistentVolumeClaim objects as part of an EphemeralVolumeSource.

Faithful to upstream core/v1 PersistentVolumeClaimTemplate.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `metadata` | [`KubernetesCoreV1ApiObjectMeta`](dev.planton.kubernetes.KubernetesCoreV1ApiObjectMeta.md) |  |  |  |
| `spec` | [`KubernetesCoreV1ApiPersistentVolumeClaimSpec`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md) | yes |  |  |

## Field Details

### metadata

[`KubernetesCoreV1ApiObjectMeta`](dev.planton.kubernetes.KubernetesCoreV1ApiObjectMeta.md)

Upstream copies labels and annotations from here onto the PVC, but the
definition agent-sandbox serves declares this object with no properties, so
the API server prunes anything set inside it. It is kept, empty, so the
shape stays upstream's; label the PVC through the claim template instead
when you need to.

Its fields are described once, on the [KubernetesCoreV1ApiObjectMeta](dev.planton.kubernetes.KubernetesCoreV1ApiObjectMeta.md) page.

### spec

[`KubernetesCoreV1ApiPersistentVolumeClaimSpec`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md) · required

The specification for the PersistentVolumeClaim. The entire content is
copied unchanged into the PVC that gets created from this template. The
same fields as in a PersistentVolumeClaim are also valid here.

Its fields are described once, on the [KubernetesCoreV1ApiPersistentVolumeClaimSpec](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md) page.

- rule: {"required":true}

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesMongodb
