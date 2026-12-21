# KubernetesCoreV1ApiTypedObjectReference

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiTypedObjectReference` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiTypedObjectReference contains enough information to let
you locate the typed referenced object.

Faithful to upstream core/v1 TypedObjectReference.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `apiGroup` | `string` |  |  |  |
| `kind` | `string` | yes |  |  |
| `name` | `string` | yes |  |  |
| `namespace` | `string` |  |  |  |

## Field Details

### apiGroup

`string` · optional (explicit presence)

`apiGroup` is the group for the resource being referenced. If APIGroup is
not specified, the specified Kind must be in the core API group. For any
other third-party types, APIGroup is required.

### kind

`string` · required

`kind` is the type of resource being referenced.

- rule: {"string":{"minLen":"1"}}

### name

`string` · required

`name` is the name of resource being referenced.

- rule: {"string":{"minLen":"1"}}

### namespace

`string` · optional (explicit presence)

`namespace` is the namespace of resource being referenced Note that when a
namespace is specified, a gateway.networking.k8s.io/ReferenceGrant object
is required in the referent namespace to allow that namespace's owner to
accept the reference. See the ReferenceGrant documentation for details.
(Alpha) This field requires the CrossNamespaceVolumeDataSource feature gate
to be enabled.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxClaim
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesMongodb
- KubernetesStatefulSet
