# KubernetesCoreV1ApiTypedLocalObjectReference

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiTypedLocalObjectReference` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiTypedLocalObjectReference contains enough information to
let you locate the typed referenced object inside the same namespace. New
uses of this type are discouraged because of difficulty describing its usage
when embedded in APIs. 1. Invalid usage help.  It is impossible to add
specific help for individual usage.  In most embedded usages, there are
particular restrictions like, "must refer only to types A and B" or "UID not
honored" or "name must be restricted". Those cannot be well described when
embedded. 2. Inconsistent validation.  Because the usages are different, the
validation rules are different by usage, which makes it hard for users to
predict what will happen. 3. The fields are both imprecise and overly
precise.  Kind is not a precise mapping to a URL. This can produce ambiguity
during interpretation and require a REST mapping.  In most cases, the
dependency is on the group,resource tuple and the version of the actual
struct is irrelevant. 4. We cannot easily change it.  Because this type is
embedded in many locations, updates to this type will affect numerous
schemas.  Don't make new APIs embed an underspecified API type they do not
control.

Instead of using this type, create a locally provided and used type that is
well-focused on your reference. For example, ServiceReferences for admission
registration:
https://github.com/kubernetes/api/blob/release-1.17/admissionregistration/v1/types.go#L533
.

Faithful to upstream core/v1 TypedLocalObjectReference.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `apiGroup` | `string` |  |  |  |
| `kind` | `string` | yes |  |  |
| `name` | `string` | yes |  |  |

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
