# KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy` -- described once here; every kind that holds it links to this page.

KubernetesAgentSandboxApiPersistentVolumeClaimRetentionPolicy is what
happens to the PersistentVolumeClaims a sandbox's volume claim templates
created when the sandbox is deleted. Faithful to upstream
PersistentVolumeClaimRetentionPolicy.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `whenDeleted` | `string` |  |  |  |

## Field Details

### whenDeleted

`string` · optional (explicit presence)

"Delete" makes the sandbox own its claims, so they are deleted with it.
"Retain" leaves them unowned, so they and their data outlive the sandbox,
and deleting them is then yours. A retained claim keeps its name: a new
sandbox with the same name, in the same namespace, with a volume claim
template of the same name mounts it, data and all, instead of creating
one, and the new sandbox's policy then applies to it. Delete a retained
claim before reusing its sandbox's name if the new sandbox must not see
the old data. A switch from "Delete" to "Retain" on an existing sandbox
takes effect when the controller next reconciles it; deleting the sandbox
before then can still delete its claims. Unset, the cluster writes
"Delete".

- rule: {"string":{"in":["Delete","Retain"]}}

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
