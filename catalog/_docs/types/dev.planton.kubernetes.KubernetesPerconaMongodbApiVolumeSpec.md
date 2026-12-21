# KubernetesPerconaMongodbApiVolumeSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiVolumeSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiVolumeSpec is a data volume: a claim, a hostPath
or an emptyDir. Faithful to upstream VolumeSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `emptyDir` | [`KubernetesCoreV1ApiEmptyDirVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiEmptyDirVolumeSource.md) |  |  |  |
| `hostPath` | [`KubernetesCoreV1ApiHostPathVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiHostPathVolumeSource.md) |  |  |  |
| `persistentVolumeClaim` | [`KubernetesPerconaMongodbApiPVCSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPVCSpec.md) |  |  |  |

## Field Details

### emptyDir

[`KubernetesCoreV1ApiEmptyDirVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiEmptyDirVolumeSource.md)

A temporary directory that lives as long as the pod. Data is lost when
the pod goes.

Its fields are described once, on the [KubernetesCoreV1ApiEmptyDirVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiEmptyDirVolumeSource.md) page.

### hostPath

[`KubernetesCoreV1ApiHostPathVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiHostPathVolumeSource.md)

A directory on the node.

Its fields are described once, on the [KubernetesCoreV1ApiHostPathVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiHostPathVolumeSource.md) page.

### persistentVolumeClaim

[`KubernetesPerconaMongodbApiPVCSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiPVCSpec.md)

A persistent volume claim per member. Takes precedence over hostPath and
emptyDir.

Its fields are described once, on the [KubernetesPerconaMongodbApiPVCSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiPVCSpec.md) page.

## Used By

- KubernetesMongodb
