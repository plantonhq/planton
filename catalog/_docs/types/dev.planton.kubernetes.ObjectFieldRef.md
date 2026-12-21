# ObjectFieldRef

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ObjectFieldRef` -- described once here; every kind that holds it links to this page.

**ObjectFieldRef** selects a field from the pod specification or status.

Supported fields include:
  metadata.name, metadata.namespace, metadata.uid,
  metadata.labels['<KEY>'], metadata.annotations['<KEY>'],
  spec.nodeName, spec.serviceAccountName,
  status.hostIP, status.podIP, status.podIPs

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `apiVersion` | `string` |  |  |  |
| `fieldPath` | `string` | yes |  |  |

## Field Details

### apiVersion

`string`

Version of the schema. Defaults to "v1".

### fieldPath

`string` · required

Path of the field to select (e.g., "metadata.name", "status.podIP").

- rule: {"required":true}

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
- KubernetesStigmer
