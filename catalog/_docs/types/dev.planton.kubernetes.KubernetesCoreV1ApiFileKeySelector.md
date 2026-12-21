# KubernetesCoreV1ApiFileKeySelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiFileKeySelector` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiFileKeySelector selects a key of the env file.

Faithful to upstream core/v1 FileKeySelector.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `volumeName` | `string` | yes |  |  |
| `path` | `string` | yes |  |  |
| `key` | `string` | yes |  |  |
| `optional` | `bool` |  |  |  |

## Field Details

### volumeName

`string` · required

The name of the volume mount containing the env file.

- rule: {"string":{"minLen":"1"}}

### path

`string` · required

The path within the volume from which to select the file. Must be relative
and may not contain the '..' path or start with '..'.

- rule: {"string":{"minLen":"1"}}

### key

`string` · required

The key within the env file. An invalid key will prevent the pod from
starting. The keys defined within a source may consist of any printable
ASCII characters except '='. During Alpha stage of the EnvFiles feature
gate, the key size is limited to 128 characters.

- rule: {"string":{"minLen":"1"}}

### optional

`bool` · optional (explicit presence)

Specify whether the file or its key must be defined. If the file or key
does not exist, then the env var is not published. If optional is set to
true and the specified key does not exist, the environment variable will
not be set in the Pod's containers.

If optional is set to false and the specified key does not exist, an error
will be returned during Pod creation.

Unset, the cluster writes false.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesMongodb
- KubernetesMongodbClusterSync
- KubernetesStatefulSet
- KubernetesStigmer
