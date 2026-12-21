# KubernetesCoreV1ApiCinderVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiCinderVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiCinderVolumeSource: Represents a cinder volume resource in
Openstack. A Cinder volume must exist before mounting to a container. The
volume must also be in the same region as the kubelet. Cinder volumes support
ownership management and SELinux relabeling.

Faithful to upstream core/v1 CinderVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `volumeID` | `string` | yes |  |  |
| `fsType` | `string` |  |  |  |
| `readOnly` | `bool` |  |  |  |
| `secretRef` | [`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) |  |  |  |

## Field Details

### volumeID

`string` · required

volumeID used to identify the volume in cinder. More info:
https://examples.k8s.io/mysql-cinder-pd/README.md

- rule: {"string":{"minLen":"1"}}

### fsType

`string`

fsType is the filesystem type to mount. Must be a filesystem type supported
by the host operating system. Examples: "ext4", "xfs", "ntfs". Implicitly
inferred to be "ext4" if unspecified. More info:
https://examples.k8s.io/mysql-cinder-pd/README.md

### readOnly

`bool`

readOnly defaults to false (read/write). ReadOnly here will force the
ReadOnly setting in VolumeMounts. More info:
https://examples.k8s.io/mysql-cinder-pd/README.md

### secretRef

[`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md)

secretRef is optional: points to a secret object containing parameters used
to connect to OpenStack.

Its fields are described once, on the [KubernetesCoreV1ApiLocalObjectReference](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) page.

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
