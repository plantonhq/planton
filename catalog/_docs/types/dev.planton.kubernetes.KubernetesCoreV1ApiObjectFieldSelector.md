# KubernetesCoreV1ApiObjectFieldSelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiObjectFieldSelector` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiObjectFieldSelector selects an APIVersioned field of an
object.

Faithful to upstream core/v1 ObjectFieldSelector.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `apiVersion` | `string` |  |  |  |
| `fieldPath` | `string` | yes |  |  |

## Field Details

### apiVersion

`string`

Version of the schema the FieldPath is written in terms of, defaults to
"v1".

### fieldPath

`string` · required

Path of the field to select in the specified API version.

- rule: {"string":{"minLen":"1"}}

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
