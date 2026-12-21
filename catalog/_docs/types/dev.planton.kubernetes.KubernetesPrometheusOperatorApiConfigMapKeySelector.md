# KubernetesPrometheusOperatorApiConfigMapKeySelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiConfigMapKeySelector` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiConfigMapKeySelector selects one key of a
Kubernetes ConfigMap in the monitor's own namespace. Faithful to upstream
core/v1 ConfigMapKeySelector. Used for non-secret material: a CA bundle, a
client certificate (never its key), an OAuth2 client id.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string \| valueFrom` | yes |  | KubernetesConfigMap (`status.outputs.configmap_name`) |
| `key` | `string` | yes |  |  |
| `optional` | `bool` |  |  |  |

## Field Details

### name

`string | valueFrom` · required

Name of the ConfigMap, in the monitor's namespace. Defaults to a
KubernetesConfigMap foreign key (its configmap_name output); pass the
literal name with `value:` for a ConfigMap Planton does not manage.

- references: KubernetesConfigMap (`status.outputs.configmap_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesConfigMap, name: <that resource's name>, fieldPath: status.outputs.configmap_name}}

### key

`string` · required

The key within the ConfigMap's `data` whose value is used. Keys under
`binaryData` are not read.

- rule: {"string":{"minLen":"1","maxLen":"253","pattern":"^[-._a-zA-Z0-9]+$"}}

### optional

`bool`

When true, a missing ConfigMap or key is tolerated instead of making the
operator skip the monitor.

## Used By

- KubernetesPodMonitor
- KubernetesServiceMonitor
