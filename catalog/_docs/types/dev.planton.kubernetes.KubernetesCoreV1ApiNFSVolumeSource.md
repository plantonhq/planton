# KubernetesCoreV1ApiNFSVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiNFSVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiNFSVolumeSource: Represents an NFS mount that lasts the
lifetime of a pod. NFS volumes do not support ownership management or SELinux
relabeling.

Faithful to upstream core/v1 NFSVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `server` | `string` | yes |  |  |
| `path` | `string` | yes |  |  |
| `readOnly` | `bool` |  |  |  |

## Field Details

### server

`string` · required

server is the hostname or IP address of the NFS server. More info:
https://kubernetes.io/docs/concepts/storage/volumes#nfs

- rule: {"string":{"minLen":"1"}}

### path

`string` · required

path that is exported by the NFS server. More info:
https://kubernetes.io/docs/concepts/storage/volumes#nfs

- rule: {"string":{"minLen":"1"}}

### readOnly

`bool`

readOnly here will force the NFS export to be mounted with read-only
permissions. Defaults to false. More info:
https://kubernetes.io/docs/concepts/storage/volumes#nfs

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
