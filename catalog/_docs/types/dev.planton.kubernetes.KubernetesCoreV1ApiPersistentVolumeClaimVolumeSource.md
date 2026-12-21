# KubernetesCoreV1ApiPersistentVolumeClaimVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPersistentVolumeClaimVolumeSource references the user's
PVC in the same namespace. This volume finds the bound PV and mounts that
volume for the pod. A PersistentVolumeClaimVolumeSource is, essentially, a
wrapper around another type of volume that is owned by someone else (the
system).

Faithful to upstream core/v1 PersistentVolumeClaimVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `claimName` | `string \| valueFrom` | yes |  | KubernetesPersistentVolumeClaim (`status.outputs.pvc_name`) |
| `readOnly` | `bool` |  |  |  |

## Field Details

### claimName

`string | valueFrom` · required

claimName is the name of a PersistentVolumeClaim in the same namespace as
the pod using this volume. More info:
https://kubernetes.io/docs/concepts/storage/persistent-volumes#persistentvolumeclaims

Defaults to a KubernetesPersistentVolumeClaim reference (its pvc_name
output); pass the literal name with `value:` for one Planton does not
manage.

- references: KubernetesPersistentVolumeClaim (`status.outputs.pvc_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesPersistentVolumeClaim, name: <that resource's name>, fieldPath: status.outputs.pvc_name}}

### readOnly

`bool`

readOnly Will force the ReadOnly setting in VolumeMounts. Default false.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesMongodb
- KubernetesStatefulSet
