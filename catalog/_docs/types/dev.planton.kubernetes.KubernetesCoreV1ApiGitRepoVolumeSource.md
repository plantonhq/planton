# KubernetesCoreV1ApiGitRepoVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiGitRepoVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiGitRepoVolumeSource: Represents a volume that is populated
with the contents of a git repository. Git repo volumes do not support
ownership management. Git repo volumes support SELinux relabeling.

DEPRECATED: GitRepo is deprecated. To provision a container with a git repo,
mount an EmptyDir into an InitContainer that clones the repo using git, then
mount the EmptyDir into the Pod's container.

Faithful to upstream core/v1 GitRepoVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `repository` | `string` | yes |  |  |
| `revision` | `string` |  |  |  |
| `directory` | `string` |  |  |  |

## Field Details

### repository

`string` · required

repository is the URL.

- rule: {"string":{"minLen":"1"}}

### revision

`string`

revision is the commit hash for the specified revision.

### directory

`string`

directory is the target directory name. Must not contain or start with
'..'.  If '.' is supplied, the volume directory will be the git repository.
Otherwise, if specified, the volume will contain the git repository in the
subdirectory with the given name.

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
