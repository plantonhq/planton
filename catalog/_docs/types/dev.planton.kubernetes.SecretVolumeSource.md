# SecretVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.SecretVolumeSource` -- described once here; every kind that holds it links to this page.

SecretVolumeSource mounts a Secret as a volume.
Works similarly to ConfigMapVolumeSource but for sensitive data.

Example:
  secret:
    name: tls-certs
    key: tls.crt
    path: server.crt

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `key` | `string` |  |  |  |
| `path` | `string` |  |  |  |
| `defaultMode` | `int32` |  |  |  |

## Field Details

### name

`string` · required

Name of the Secret to mount.

- rule: {"required":true}

### key

`string`

Specific key from the Secret to mount as a single file.
If not specified, all keys are mounted as files in the directory.

### path

`string`

If key is specified, this is the filename to use for the mounted file.
Defaults to the key name if not specified.

### defaultMode

`int32`

Mode bits to use on created files. Must be a value between 0 and 0777.
Defaults to 0644.

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesLangfuse
- KubernetesOtelCollector
- KubernetesStatefulSet
