# KubernetesCoreV1ApiHTTPHeader

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiHTTPHeader` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiHTTPHeader describes a custom header to be used in HTTP
probes.

Faithful to upstream core/v1 HTTPHeader.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `value` | `string` | yes |  |  |

## Field Details

### name

`string` · required

The header field name. This will be canonicalized upon output, so
case-variant names will be understood as the same header.

- rule: {"string":{"minLen":"1"}}

### value

`string` · required

The header field value.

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
