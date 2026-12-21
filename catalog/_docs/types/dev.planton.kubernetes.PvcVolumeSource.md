# PvcVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.PvcVolumeSource` -- described once here; every kind that holds it links to this page.

PvcVolumeSource mounts an existing PersistentVolumeClaim.

For StatefulSets: The claimName can reference a volumeClaimTemplate name,
and the StatefulSet controller will automatically handle per-pod PVC binding.

Example:
  pvc:
    claimName: data-volume
    readOnly: false

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `claimName` | `string` | yes |  |  |
| `readOnly` | `bool` |  |  |  |

## Field Details

### claimName

`string` · required

Name of the PersistentVolumeClaim to mount.
For StatefulSets, this can be the name of a volumeClaimTemplate.

- rule: {"required":true}

### readOnly

`bool`

Whether the PVC should be mounted read-only.
Default is false.

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesLangfuse
- KubernetesOtelCollector
- KubernetesStatefulSet
