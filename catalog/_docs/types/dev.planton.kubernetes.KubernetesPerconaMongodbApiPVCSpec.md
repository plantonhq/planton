# KubernetesPerconaMongodbApiPVCSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiPVCSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiPVCSpec is the claim a pod group's volume is
made from: Kubernetes' PersistentVolumeClaimSpec, plus labels and
annotations the operator puts on every claim it creates from it. Faithful
to upstream PVCSpec.

The operator turns it into the StatefulSet's volume claim template, so a
claim exists per member. Its `resources.requests.storage` is the volume
size; raising it later expands the volume only when
`storageScaling.enableVolumeScaling` is on and the storage class allows
expansion.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `annotations` | `map<string, string>` |  |  |  |
| `labels` | `map<string, string>` |  |  |  |
| `accessModes` | `[]string` |  |  |  |
| `selector` | [`KubernetesCoreV1ApiLabelSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md) |  |  |  |
| `resources` | [`KubernetesCoreV1ApiVolumeResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeResourceRequirements.md) |  |  |  |
| `volumeName` | `string` |  |  |  |
| `storageClassName` | `string \| valueFrom` |  |  | KubernetesStorageClass (`status.outputs.storage_class_name`) |
| `volumeMode` | `string` |  |  |  |
| `dataSource` | [`KubernetesCoreV1ApiTypedLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiTypedLocalObjectReference.md) |  |  |  |
| `dataSourceRef` | [`KubernetesCoreV1ApiTypedObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiTypedObjectReference.md) |  |  |  |
| `volumeAttributesClassName` | `string` |  |  |  |

## Field Details

### annotations

`map<string, string>`

Annotations the operator puts on each claim.

### labels

`map<string, string>`

Labels the operator puts on each claim.

### accessModes

`[]string`

accessModes contains the desired access modes the volume should have. More
info:
https://kubernetes.io/docs/concepts/storage/persistent-volumes#access-modes-1

- rule: {"repeated":{"items":{"string":{"in":["ReadWriteOnce","ReadOnlyMany","ReadWriteMany","ReadWriteOncePod"]}}}}

### selector

[`KubernetesCoreV1ApiLabelSelector`](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md)

selector is a label query over volumes to consider for binding.

Its fields are described once, on the [KubernetesCoreV1ApiLabelSelector](dev.planton.kubernetes.KubernetesCoreV1ApiLabelSelector.md) page.

### resources

[`KubernetesCoreV1ApiVolumeResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeResourceRequirements.md)

resources represents the minimum resources the volume should have. Users
are allowed to specify resource requirements that are lower than previous
value but must still be higher than capacity recorded in the status field
of the claim. More info:
https://kubernetes.io/docs/concepts/storage/persistent-volumes#resources

Its fields are described once, on the [KubernetesCoreV1ApiVolumeResourceRequirements](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeResourceRequirements.md) page.

### volumeName

`string`

volumeName is the binding reference to the PersistentVolume backing this
claim.

### storageClassName

`string | valueFrom`

storageClassName is the name of the StorageClass required by the claim.
More info:
https://kubernetes.io/docs/concepts/storage/persistent-volumes#class-1

Defaults to a KubernetesStorageClass reference (its storage_class_name
output); pass the literal name with `value:` for one Planton does not
manage.

- references: KubernetesStorageClass (`status.outputs.storage_class_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesStorageClass, name: <that resource's name>, fieldPath: status.outputs.storage_class_name}}

### volumeMode

`string` · optional (explicit presence)

volumeMode defines what type of volume is required by the claim. Value of
Filesystem is implied when not included in claim spec.

- rule: {"string":{"in":["Block","Filesystem"]}}

### dataSource

[`KubernetesCoreV1ApiTypedLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiTypedLocalObjectReference.md)

dataSource field can be used to specify either: * An existing
VolumeSnapshot object (snapshot.storage.k8s.io/VolumeSnapshot) * An
existing PVC (PersistentVolumeClaim) If the provisioner or an external
controller can support the specified data source, it will create a new
volume based on the contents of the specified data source. dataSource
contents will be copied to dataSourceRef, and dataSourceRef contents will
be copied to dataSource when dataSourceRef.namespace is not specified. If
the namespace is specified, then dataSourceRef will not be copied to
dataSource.

Its fields are described once, on the [KubernetesCoreV1ApiTypedLocalObjectReference](dev.planton.kubernetes.KubernetesCoreV1ApiTypedLocalObjectReference.md) page.

### dataSourceRef

[`KubernetesCoreV1ApiTypedObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiTypedObjectReference.md)

dataSourceRef specifies the object from which to populate the volume with
data, if a non-empty volume is desired. This may be any object from a
non-empty API group (non core object) or a PersistentVolumeClaim object.
When this field is specified, volume binding will only succeed if the type
of the specified object matches some installed volume populator or dynamic
provisioner. This field will replace the functionality of the dataSource
field and as such if both fields are non-empty, they must have the same
value. For backwards compatibility, when namespace isn't specified in
dataSourceRef, both fields (dataSource and dataSourceRef) will be set to
the same value automatically if one of them is empty and the other is
non-empty. When namespace is specified in dataSourceRef, dataSource isn't
set to the same value and must be empty. There are three important
differences between dataSource and dataSourceRef: * While dataSource only
allows two specific types of objects, dataSourceRef allows any non-core
object, as well as PersistentVolumeClaim objects. * While dataSource
ignores disallowed values (dropping them), dataSourceRef preserves all
values, and generates an error if a disallowed value is specified. * While
dataSource only allows local objects, dataSourceRef allows objects in any
namespaces. (Alpha) Using the namespace field of dataSourceRef requires the
CrossNamespaceVolumeDataSource feature gate to be enabled.

Its fields are described once, on the [KubernetesCoreV1ApiTypedObjectReference](dev.planton.kubernetes.KubernetesCoreV1ApiTypedObjectReference.md) page.

### volumeAttributesClassName

`string` · optional (explicit presence)

volumeAttributesClassName may be used to set the VolumeAttributesClass used
by this claim. If specified, the CSI driver will create or update the
volume with the attributes defined in the corresponding
VolumeAttributesClass. This has a different purpose than storageClassName,
it can be changed after the claim is created. An empty string or nil value
indicates that no VolumeAttributesClass will be applied to the claim. If
the claim enters an Infeasible error state, this field can be reset to its
previous value (including nil) to cancel the modification. If the resource
referred to by volumeAttributesClass does not exist, this
PersistentVolumeClaim will be set to a Pending state, as reflected by the
modifyVolumeStatus field, until such as a resource exists. More info:
https://kubernetes.io/docs/concepts/storage/volume-attributes-classes/

## Used By

- KubernetesMongodb
