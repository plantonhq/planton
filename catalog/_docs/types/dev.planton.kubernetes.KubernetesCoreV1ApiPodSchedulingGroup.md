# KubernetesCoreV1ApiPodSchedulingGroup

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPodSchedulingGroup` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPodSchedulingGroup identifies the runtime scheduling group
instance that a Pod belongs to. The scheduler uses this information to apply
workload-aware scheduling semantics. Exactly one field must be specified.

Faithful to upstream core/v1 PodSchedulingGroup.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `podGroupName` | `string` |  |  |  |

## Field Details

### podGroupName

`string` · optional (explicit presence)

`podGroupName` specifies the name of the standalone PodGroup object that
represents the runtime instance of this group. Must be a DNS subdomain.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
