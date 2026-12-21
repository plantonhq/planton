# EnvVar

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.EnvVar` -- described once here; every kind that holds it links to this page.

**EnvVar** represents a single environment variable for a container.

Supports all Kubernetes-native value sources plus Planton cross-resource references.
Exactly one source must be set for each entry.

Example (YAML):
```yaml
variables:
  - name: DATABASE_HOST
    value: "db.example.com"
  - name: DATABASE_PORT
    valueFrom:
      kind: PostgresCluster
      name: my-postgres
      fieldPath: "status.outputs.port"
  - name: APP_SETTING
    configMapKeyRef:
      name: app-config
      key: setting-key
  - name: POD_NAME
    fieldRef:
      fieldPath: "metadata.name"
  - name: CPU_LIMIT
    resourceFieldRef:
      resource: "limits.cpu"
  - name: CACHE_DIR
    fileKeyRef:
      volumeName: config
      path: app.env
      key: CACHE_DIR
```

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `value` | `string` |  |  |  |
| `valueFrom` | [`ValueFromRef`](dev.planton.shared.foreignkey.v1.ValueFromRef.md) |  |  |  |
| `configMapKeyRef` | [`ConfigMapKeyRef`](dev.planton.kubernetes.ConfigMapKeyRef.md) |  |  |  |
| `fieldRef` | [`ObjectFieldRef`](dev.planton.kubernetes.ObjectFieldRef.md) |  |  |  |
| `resourceFieldRef` | [`ResourceFieldRef`](dev.planton.kubernetes.ResourceFieldRef.md) |  |  |  |
| `fileKeyRef` | [`KubernetesCoreV1ApiFileKeySelector`](dev.planton.kubernetes.KubernetesCoreV1ApiFileKeySelector.md) |  |  |  |

## Field Details

### name

`string` · required

The environment variable name.
Must be a valid C_IDENTIFIER: starts with a letter or underscore,
followed by letters, digits, or underscores.

- rule: Must be a valid C_IDENTIFIER (start with letter/underscore, contain only letters, digits, underscores)
- rule: {"required":true}

### value

`string`

Direct literal value.

### valueFrom

[`ValueFromRef`](dev.planton.shared.foreignkey.v1.ValueFromRef.md)

Reference to another Planton resource's field.
The orchestrator resolves this and populates the value before invoking IaC modules.

Its fields are described once, on the [ValueFromRef](dev.planton.shared.foreignkey.v1.ValueFromRef.md) page.

### configMapKeyRef

[`ConfigMapKeyRef`](dev.planton.kubernetes.ConfigMapKeyRef.md)

Reference to a key in a Kubernetes ConfigMap.

Its fields are described once, on the [ConfigMapKeyRef](dev.planton.kubernetes.ConfigMapKeyRef.md) page.

### fieldRef

[`ObjectFieldRef`](dev.planton.kubernetes.ObjectFieldRef.md)

Reference to a pod-level field (metadata.name, status.podIP, etc.).

Its fields are described once, on the [ObjectFieldRef](dev.planton.kubernetes.ObjectFieldRef.md) page.

### resourceFieldRef

[`ResourceFieldRef`](dev.planton.kubernetes.ResourceFieldRef.md)

Reference to container resource limits or requests (limits.cpu, requests.memory, etc.).

Its fields are described once, on the [ResourceFieldRef](dev.planton.kubernetes.ResourceFieldRef.md) page.

### fileKeyRef

[`KubernetesCoreV1ApiFileKeySelector`](dev.planton.kubernetes.KubernetesCoreV1ApiFileKeySelector.md)

`fileKeyRef` selects a key of the env file. Requires the EnvFiles feature
gate to be enabled.

Its fields are described once, on the [KubernetesCoreV1ApiFileKeySelector](dev.planton.kubernetes.KubernetesCoreV1ApiFileKeySelector.md) page.

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
- KubernetesStigmer
