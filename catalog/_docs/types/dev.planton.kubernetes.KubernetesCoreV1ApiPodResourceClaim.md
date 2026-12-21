# KubernetesCoreV1ApiPodResourceClaim

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPodResourceClaim` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPodResourceClaim references exactly one ResourceClaim,
either directly or by naming a ResourceClaimTemplate which is then turned
into a ResourceClaim for the pod.

It adds a name to it that uniquely identifies the ResourceClaim inside the
Pod. Containers that need access to the ResourceClaim reference it with this
name.

When the DRAWorkloadResourceClaims feature gate is enabled and this Pod
belongs to a PodGroup, a PodResourceClaim is matched to a
PodGroupResourceClaim if all of their fields are equal (Name,
ResourceClaimName, and ResourceClaimTemplateName). A matched claim references
a single ResourceClaim shared across all Pods in the PodGroup, reserved for
the PodGroup in ResourceClaimStatus.ReservedFor rather than for individual
Pods.

Faithful to upstream core/v1 PodResourceClaim.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `resourceClaimName` | `string` |  |  |  |
| `resourceClaimTemplateName` | `string` |  |  |  |

## Field Details

### name

`string` · required

`name` uniquely identifies this resource claim inside the pod. This must be
a DNS_LABEL.

- rule: {"string":{"minLen":"1"}}

### resourceClaimName

`string` · optional (explicit presence)

`resourceClaimName` is the name of a ResourceClaim object in the same
namespace as this pod.

Exactly one of ResourceClaimName and ResourceClaimTemplateName must be set.

### resourceClaimTemplateName

`string` · optional (explicit presence)

`resourceClaimTemplateName` is the name of a ResourceClaimTemplate object
in the same namespace as this pod.

The template will be used to create a new ResourceClaim, which will be
bound to this pod. When this pod is deleted, the ResourceClaim will also be
deleted. The pod name and resource name, along with a generated component,
will be used to form a unique name for the ResourceClaim, which will be
recorded in pod.status.resourceClaimStatuses.

When the DRAWorkloadResourceClaims feature gate is enabled and the pod
belongs to a PodGroup that defines a PodGroupResourceClaim with the same
Name and ResourceClaimTemplateName, this PodResourceClaim resolves to the
ResourceClaim generated for the PodGroup. All pods in the group that define
an equivalent PodResourceClaim matching the PodGroupResourceClaim's Name
and ResourceClaimTemplateName share the same generated ResourceClaim.
ResourceClaims generated for a PodGroup are owned by the PodGroup and their
lifecycles are tied to the PodGroup instead of any individual pod.

This field is immutable and no changes will be made to the corresponding
ResourceClaim by the control plane after creating the ResourceClaim.

Exactly one of ResourceClaimName and ResourceClaimTemplateName must be set.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
