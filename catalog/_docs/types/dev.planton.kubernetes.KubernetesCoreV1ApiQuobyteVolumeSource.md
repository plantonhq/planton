# KubernetesCoreV1ApiQuobyteVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiQuobyteVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiQuobyteVolumeSource: Represents a Quobyte mount that lasts
the lifetime of a pod. Quobyte volumes do not support ownership management or
SELinux relabeling.

Faithful to upstream core/v1 QuobyteVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `registry` | `string` | yes |  |  |
| `volume` | `string` | yes |  |  |
| `readOnly` | `bool` |  |  |  |
| `user` | `string` |  |  |  |
| `group` | `string` |  |  |  |
| `tenant` | `string` |  |  |  |

## Field Details

### registry

`string` · required

registry represents a single or multiple Quobyte Registry services
specified as a string as host:port pair (multiple entries are separated
with commas) which acts as the central registry for volumes.

- rule: {"string":{"minLen":"1"}}

### volume

`string` · required

volume is a string that references an already created Quobyte volume by
name.

- rule: {"string":{"minLen":"1"}}

### readOnly

`bool`

readOnly here will force the Quobyte volume to be mounted with read-only
permissions. Defaults to false.

### user

`string`

user to map volume access to Defaults to serivceaccount user.

### group

`string`

group to map volume access to Default is no group.

### tenant

`string`

tenant owning the given Quobyte volume in the Backend Used with dynamically
provisioned Quobyte volumes, value is set by the plugin.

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
