# KubernetesCoreV1ApiGlusterfsVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiGlusterfsVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiGlusterfsVolumeSource: Represents a Glusterfs mount that
lasts the lifetime of a pod. Glusterfs volumes do not support ownership
management or SELinux relabeling.

Faithful to upstream core/v1 GlusterfsVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `endpoints` | `string` | yes |  |  |
| `path` | `string` | yes |  |  |
| `readOnly` | `bool` |  |  |  |

## Field Details

### endpoints

`string` · required

endpoints is the endpoint name that details Glusterfs topology.

- rule: {"string":{"minLen":"1"}}

### path

`string` · required

path is the Glusterfs volume path. More info:
https://examples.k8s.io/volumes/glusterfs/README.md#create-a-pod

- rule: {"string":{"minLen":"1"}}

### readOnly

`bool`

readOnly here will force the Glusterfs volume to be mounted with read-only
permissions. Defaults to false. More info:
https://examples.k8s.io/volumes/glusterfs/README.md#create-a-pod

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
