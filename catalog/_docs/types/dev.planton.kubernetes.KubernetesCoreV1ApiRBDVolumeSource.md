# KubernetesCoreV1ApiRBDVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiRBDVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiRBDVolumeSource: Represents a Rados Block Device mount
that lasts the lifetime of a pod. RBD volumes support ownership management
and SELinux relabeling.

Faithful to upstream core/v1 RBDVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `monitors` | `[]string` | yes |  |  |
| `image` | `string` | yes |  |  |
| `fsType` | `string` |  |  |  |
| `pool` | `string` |  |  |  |
| `user` | `string` |  |  |  |
| `keyring` | `string` |  |  |  |
| `secretRef` | [`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) |  |  |  |
| `readOnly` | `bool` |  |  |  |

## Field Details

### monitors

`[]string` · required

monitors is a collection of Ceph monitors. More info:
https://examples.k8s.io/volumes/rbd/README.md#how-to-use-it

- rule: {"repeated":{"minItems":"1"}}

### image

`string` · required

image is the rados image name. More info:
https://examples.k8s.io/volumes/rbd/README.md#how-to-use-it

- rule: {"string":{"minLen":"1"}}

### fsType

`string`

fsType is the filesystem type of the volume that you want to mount. Tip:
Ensure that the filesystem type is supported by the host operating system.
Examples: "ext4", "xfs", "ntfs". Implicitly inferred to be "ext4" if
unspecified. More info:
https://kubernetes.io/docs/concepts/storage/volumes#rbd

### pool

`string`

pool is the rados pool name. Default is rbd. More info:
https://examples.k8s.io/volumes/rbd/README.md#how-to-use-it

Unset, the cluster writes "rbd".

### user

`string`

user is the rados user name. Default is admin. More info:
https://examples.k8s.io/volumes/rbd/README.md#how-to-use-it

Unset, the cluster writes "admin".

### keyring

`string`

keyring is the path to key ring for RBDUser. Default is /etc/ceph/keyring.
More info: https://examples.k8s.io/volumes/rbd/README.md#how-to-use-it

Unset, the cluster writes "/etc/ceph/keyring".

### secretRef

[`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md)

secretRef is name of the authentication secret for RBDUser. If provided
overrides keyring. Default is nil. More info:
https://examples.k8s.io/volumes/rbd/README.md#how-to-use-it

Its fields are described once, on the [KubernetesCoreV1ApiLocalObjectReference](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) page.

### readOnly

`bool`

readOnly here will force the ReadOnly setting in VolumeMounts. Defaults to
false. More info:
https://examples.k8s.io/volumes/rbd/README.md#how-to-use-it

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
