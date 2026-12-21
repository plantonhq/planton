# KubernetesCoreV1ApiResourceRequirements

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiResourceRequirements describes the compute resource
requirements.

Faithful to upstream core/v1 ResourceRequirements.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `limits` | `map<string, string>` |  |  |  |
| `requests` | `map<string, string>` |  |  |  |
| `claims` | [`[]KubernetesCoreV1ApiResourceClaim`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceClaim.md) |  |  |  |

## Field Details

### limits

`map<string, string>`

`limits` describes the maximum amount of compute resources allowed. More
info:
https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/

- rule: {"map":{"values":{"string":{"pattern":"^(\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))(([KMGTPE]i)|[numkMGTPE]|([eE](\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))))?$"}}}}

### requests

`map<string, string>`

`requests` describes the minimum amount of compute resources required. If
Requests is omitted for a container, it defaults to Limits if that is
explicitly specified, otherwise to an implementation-defined value.
Requests cannot exceed Limits. More info:
https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/

- rule: {"map":{"values":{"string":{"pattern":"^(\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))(([KMGTPE]i)|[numkMGTPE]|([eE](\\+|-)?(([0-9]+(\\.[0-9]*)?)|(\\.[0-9]+))))?$"}}}}

### claims

[`[]KubernetesCoreV1ApiResourceClaim`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceClaim.md)

`claims` lists the names of resources, defined in spec.resourceClaims, that
are used by this container.

This field depends on the DynamicResourceAllocation feature gate.

This field is immutable. It can only be set for containers.

Its fields are described once, on the [[]KubernetesCoreV1ApiResourceClaim](dev.planton.kubernetes.KubernetesCoreV1ApiResourceClaim.md) page.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesAgentSubstrateWorkerPool
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesMongodb
- KubernetesMongodbClusterSync
- KubernetesPerconaMongoOperator
- KubernetesStatefulSet
- KubernetesStigmer
