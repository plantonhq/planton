# KubernetesCoreV1ApiISCSIVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiISCSIVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiISCSIVolumeSource: Represents an ISCSI disk. ISCSI volumes
can only be mounted as read/write once. ISCSI volumes support ownership
management and SELinux relabeling.

Faithful to upstream core/v1 ISCSIVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `targetPortal` | `string` | yes |  |  |
| `iqn` | `string` | yes |  |  |
| `lun` | `int32` | yes |  |  |
| `iscsiInterface` | `string` |  |  |  |
| `fsType` | `string` |  |  |  |
| `readOnly` | `bool` |  |  |  |
| `portals` | `[]string` |  |  |  |
| `chapAuthDiscovery` | `bool` |  |  |  |
| `chapAuthSession` | `bool` |  |  |  |
| `secretRef` | [`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) |  |  |  |
| `initiatorName` | `string` |  |  |  |

## Field Details

### targetPortal

`string` · required

targetPortal is iSCSI Target Portal. The Portal is either an IP or
ip_addr:port if the port is other than default (typically TCP ports 860 and
3260).

- rule: {"string":{"minLen":"1"}}

### iqn

`string` · required

iqn is the target iSCSI Qualified Name.

- rule: {"string":{"minLen":"1"}}

### lun

`int32` · required · optional (explicit presence)

lun represents iSCSI Target Lun number.

- rule: {"required":true}

### iscsiInterface

`string`

iscsiInterface is the interface Name that uses an iSCSI transport. Defaults
to 'default' (tcp).

Unset, the cluster writes "default".

### fsType

`string`

fsType is the filesystem type of the volume that you want to mount. Tip:
Ensure that the filesystem type is supported by the host operating system.
Examples: "ext4", "xfs", "ntfs". Implicitly inferred to be "ext4" if
unspecified. More info:
https://kubernetes.io/docs/concepts/storage/volumes#iscsi

### readOnly

`bool`

readOnly here will force the ReadOnly setting in VolumeMounts. Defaults to
false.

### portals

`[]string`

portals is the iSCSI Target Portal List. The portal is either an IP or
ip_addr:port if the port is other than default (typically TCP ports 860 and
3260).

### chapAuthDiscovery

`bool`

chapAuthDiscovery defines whether support iSCSI Discovery CHAP
authentication.

### chapAuthSession

`bool`

chapAuthSession defines whether support iSCSI Session CHAP authentication.

### secretRef

[`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md)

secretRef is the CHAP Secret for iSCSI target and initiator authentication.

Its fields are described once, on the [KubernetesCoreV1ApiLocalObjectReference](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) page.

### initiatorName

`string` · optional (explicit presence)

initiatorName is the custom iSCSI Initiator Name. If initiatorName is
specified with iscsiInterface simultaneously, new iSCSI interface <target
portal>:<volume name> will be created for the connection.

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
