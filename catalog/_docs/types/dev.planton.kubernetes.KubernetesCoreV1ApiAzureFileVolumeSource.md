# KubernetesCoreV1ApiAzureFileVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiAzureFileVolumeSource` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiAzureFileVolumeSource: AzureFile represents an Azure File
Service mount on the host and bind mount to the pod.

Faithful to upstream core/v1 AzureFileVolumeSource.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `secretName` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `shareName` | `string` | yes |  |  |
| `readOnly` | `bool` |  |  |  |

## Field Details

### secretName

`string | valueFrom` · required

secretName is the  name of secret that contains Azure Storage Account Name
and Key.

Defaults to a KubernetesSecret reference (its secret_name output); pass the
literal name with `value:` for one Planton does not manage.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### shareName

`string` · required

shareName is the azure share Name.

- rule: {"string":{"minLen":"1"}}

### readOnly

`bool`

readOnly defaults to false (read/write). ReadOnly here will force the
ReadOnly setting in VolumeMounts.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesMongodb
- KubernetesStatefulSet
