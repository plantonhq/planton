# EmptyDirVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.EmptyDirVolumeSource` -- described once here; every kind that holds it links to this page.

EmptyDirVolumeSource creates an empty directory for temporary storage.
The directory is created when a pod is assigned to a node and exists as long as the pod runs.
Data is deleted when the pod is removed.

Use cases:
- Scratch space for computations
- Checkpoint storage for crash recovery
- Shared space between containers in a pod

Example - Default (disk-backed):
  emptyDir: {}

Example - Memory-backed (faster, but uses RAM):
  emptyDir:
    medium: Memory
    sizeLimit: 256Mi

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `medium` | `string` |  |  |  |
| `sizeLimit` | `string` |  |  |  |

## Field Details

### medium

`string`

Medium for the empty directory.
"" (default) uses the node's default medium (typically disk).
"Memory" uses a tmpfs (RAM-backed filesystem).

Memory-backed volumes are faster but:
- Count against container memory limits
- Are lost on node restart
- Should have sizeLimit set to prevent OOM

- rule: Medium must be either "" or "Memory"

### sizeLimit

`string`

Size limit for the empty directory.
Format: Kubernetes quantity (e.g., "1Gi", "500Mi").
Only strictly enforced when medium is "Memory".
For disk-backed volumes, this is a best-effort limit.

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesLangfuse
- KubernetesOtelCollector
- KubernetesStatefulSet
