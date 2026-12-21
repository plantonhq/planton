# KubernetesCoreV1ApiCephFSVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiCephFSVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiCephFSVolumeSource: Represents a Ceph Filesystem mount
that lasts the lifetime of a pod Cephfs volumes do not support ownership
management or SELinux relabeling.

Faithful to upstream core/v1 CephFSVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `monitors` | `[]string` | yes |  |  |
| `path` | `string` |  |  |  |
| `user` | `string` |  |  |  |
| `secretFile` | `string` |  |  |  |
| `secretRef` | [`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) |  |  |  |
| `readOnly` | `bool` |  |  |  |

## Field Details

### monitors

`[]string` · required

monitors is Required: Monitors is a collection of Ceph monitors More info:
https://examples.k8s.io/volumes/cephfs/README.md#how-to-use-it

- rule: {"repeated":{"minItems":"1"}}

### path

`string`

path is Optional: Used as the mounted root, rather than the full Ceph tree,
default is /.

### user

`string`

user is optional: User is the rados user name, default is admin More info:
https://examples.k8s.io/volumes/cephfs/README.md#how-to-use-it

### secretFile

`string`

secretFile is Optional: SecretFile is the path to key ring for User,
default is /etc/ceph/user.secret More info:
https://examples.k8s.io/volumes/cephfs/README.md#how-to-use-it

### secretRef

[`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md)

secretRef is Optional: SecretRef is reference to the authentication secret
for User, default is empty. More info:
https://examples.k8s.io/volumes/cephfs/README.md#how-to-use-it

Its fields are described once, on the [KubernetesCoreV1ApiLocalObjectReference](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) page.

### readOnly

`bool`

readOnly is Optional: Defaults to false (read/write). ReadOnly here will
force the ReadOnly setting in VolumeMounts. More info:
https://examples.k8s.io/volumes/cephfs/README.md#how-to-use-it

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
