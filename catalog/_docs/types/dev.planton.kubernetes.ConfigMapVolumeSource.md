# ConfigMapVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ConfigMapVolumeSource` -- described once here; every kind that holds it links to this page.

ConfigMapVolumeSource mounts a ConfigMap as a volume.
The ConfigMap can be one defined in spec.config_maps or an existing ConfigMap in the namespace.

When 'key' is specified, only that key is mounted as a single file.
When 'key' is not specified, all keys are mounted as files in the directory.

Example - Mount entire ConfigMap as directory:
  configMap:
    name: app-config

Example - Mount single key as file:
  configMap:
    name: app-config
    key: database.yaml
    path: db-config.yaml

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

Name of the ConfigMap to mount.
Can reference a ConfigMap defined in spec.config_maps or an existing one in the namespace.

- rule: {"required":true}

### key

`string`

Specific key from the ConfigMap to mount as a single file.
If not specified, all keys are mounted as files in the directory.

### path

`string`

If key is specified, this is the filename to use for the mounted file.
Defaults to the key name if not specified.
Example: key="config" path="app.yaml" mounts the "config" key as "app.yaml"

### defaultMode

`int32`

Mode bits to use on created files. Must be a value between 0 and 0777.
Defaults to 0644.
Use 0755 (493 in decimal) for executable scripts.

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesLangfuse
- KubernetesOtelCollector
- KubernetesStatefulSet
