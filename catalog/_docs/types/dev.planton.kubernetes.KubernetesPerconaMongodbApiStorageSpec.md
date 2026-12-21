# KubernetesPerconaMongodbApiStorageSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiStorageSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiStorageSpec is a dedicated volume for the
journal or the logs. Faithful to upstream StorageSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `persistentVolumeClaim` | [`KubernetesPerconaMongodbApiPVCSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPVCSpec.md) |  |  |  |

## Field Details

### persistentVolumeClaim

[`KubernetesPerconaMongodbApiPVCSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPVCSpec.md)

The claim backing the volume.

Its fields are described once, on the [KubernetesPerconaMongodbApiPVCSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiPVCSpec.md) page.

## Validation Rules

- `storage.claim_has_size`: A dedicated volume's claim needs its size: set persistentVolumeClaim.resources.requests.storage.

## Used By

- KubernetesMongodb
