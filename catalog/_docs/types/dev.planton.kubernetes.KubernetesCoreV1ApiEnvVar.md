# KubernetesCoreV1ApiEnvVar

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiEnvVar represents an environment variable present in a
Container.

Faithful to upstream core/v1 EnvVar.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `value` | `string` |  |  |  |
| `valueFrom` | [`KubernetesCoreV1ApiEnvVarSource`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVarSource.md) |  |  |  |

## Field Details

### name

`string` · required

`name` of the environment variable. May consist of any printable ASCII
characters except '='.

- rule: {"string":{"minLen":"1"}}

### value

`string`

Variable references $(VAR_NAME) are expanded using the previously defined
environment variables in the container and any service environment
variables. If a variable cannot be resolved, the reference in the input
string will be unchanged. Double $$ are reduced to a single $, which allows
for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the
string literal "$(VAR_NAME)". Escaped references will never be expanded,
regardless of whether the variable exists or not. Defaults to "".

### valueFrom

[`KubernetesCoreV1ApiEnvVarSource`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVarSource.md)

Source for the environment variable's value. Cannot be used if value is not
empty.

Its fields are described once, on the [KubernetesCoreV1ApiEnvVarSource](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVarSource.md) page.

- rule: Set exactly one of configMapKeyRef, fieldRef, fileKeyRef, resourceFieldRef, secretKeyRef

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesMongodb
- KubernetesMongodbClusterSync
