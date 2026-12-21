# KubernetesCoreV1ApiPersistentVolumeClaim

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaim` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPersistentVolumeClaim is a user's request for and claim
to a persistent volume.

Faithful to upstream core/v1 PersistentVolumeClaim. A custom resource that
embeds whole claims (an operator's sidecar volume claims, which it turns into
a StatefulSet's volume claim templates) serves this shape; the claim's own
name is how a container's volume mount refers to it.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `apiVersion` | `string` |  |  |  |
| `kind` | `string` |  |  |  |
| `metadata` | [`KubernetesCoreV1ApiObjectMeta`](dev.planton.kubernetes.KubernetesCoreV1ApiObjectMeta.md) |  |  |  |
| `spec` | [`KubernetesCoreV1ApiPersistentVolumeClaimSpec`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md) |  |  |  |
| `status` | [`KubernetesCoreV1ApiPersistentVolumeClaimStatus`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimStatus.md) |  |  |  |

## Field Details

### apiVersion

`string`

APIVersion defines the versioned schema of this representation of an
object. Servers should convert recognized schemas to the latest internal
value, and may reject unrecognized values. More info:
https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources

### kind

`string`

Kind is a string value representing the REST resource this object
represents. Servers may infer this from the endpoint the client submits
requests to. Cannot be updated. In CamelCase. More info:
https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds

### metadata

[`KubernetesCoreV1ApiObjectMeta`](dev.planton.kubernetes.KubernetesCoreV1ApiObjectMeta.md)

Standard object's metadata. A custom resource that embeds claims usually
serves this object with no properties, so the API server keeps nothing set
inside it; the shape stays upstream's. More info:
https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#metadata

Its fields are described once, on the [KubernetesCoreV1ApiObjectMeta](dev.planton.kubernetes.KubernetesCoreV1ApiObjectMeta.md) page.

### spec

[`KubernetesCoreV1ApiPersistentVolumeClaimSpec`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md)

spec defines the desired characteristics of a volume requested by a pod
author. More info:
https://kubernetes.io/docs/concepts/storage/persistent-volumes#persistentvolumeclaims

Its fields are described once, on the [KubernetesCoreV1ApiPersistentVolumeClaimSpec](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec.md) page.

### status

[`KubernetesCoreV1ApiPersistentVolumeClaimStatus`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimStatus.md)

status represents the current information/status of a persistent volume
claim. Read-only: a manifest has no reason to set it. More info:
https://kubernetes.io/docs/concepts/storage/persistent-volumes#persistentvolumeclaims

Its fields are described once, on the [KubernetesCoreV1ApiPersistentVolumeClaimStatus](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimStatus.md) page.

## Used By

- KubernetesMongodb
