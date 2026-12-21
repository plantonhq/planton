# SecretEnvVar

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.SecretEnvVar` -- described once here; every kind that holds it links to this page.

**SecretEnvVar** represents a single secret environment variable for a container.

The value is either given directly (the module writes it into a Kubernetes Secret the
container reads), referenced from an existing Kubernetes Secret, resolved from another
Planton resource's output, or -- when the pod's secrets arrive through external-secrets
(WorkloadPod.secret_delivery) -- named by where it lives in the store (`remoteRef`), for the
External Secrets Operator to read there itself.

`value` is a secret field: on Planton it takes only a reference to a managed secret
(`$secret/<slug>`, or `$secret/@<env>/<slug>` for an environment's own), which the runner
resolves at deploy, so the secret itself is never stored with the resource. A deploy without
the platform takes the literal.

Example (YAML):
```yaml
secrets:
  - name: DATABASE_PASSWORD
    value: $secret/@prod/database-password
  - name: API_KEY
    secretRef:
      name: my-secrets
      key: api-key
  - name: RATING_ENGINE_API_KEY
    remoteRef:
      key: planton--acme--env--prod--rating-engine-api-key
  - name: CONNECTION_STRING
    valueFrom:
      kind: PostgresCluster
      name: my-postgres
      fieldPath: "status.outputs.connection_string"
```

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `value` | `string` (sensitive) |  |  |  |
| `secretRef` | [`KubernetesSecretKeyRef`](dev.planton.kubernetes.KubernetesSecretKeyRef.md) |  |  |  |
| `valueFrom` | [`ValueFromRef`](dev.planton.shared.foreignkey.v1.ValueFromRef.md) |  |  |  |
| `remoteRef` | [`SecretEnvRemoteRef`](dev.planton.kubernetes.SecretEnvRemoteRef.md) |  |  |  |

## Field Details

### name

`string` · required

The environment variable name.

- rule: Must be a valid C_IDENTIFIER (start with letter/underscore, contain only letters, digits, underscores)
- rule: {"required":true}

### value

`string` · sensitive

The secret's value: on Planton a `$secret/<slug>` reference, resolved at deploy; on a
deploy without the platform, the literal. The module writes it into a Kubernetes Secret
and the environment variable references that Secret.

### secretRef

[`KubernetesSecretKeyRef`](dev.planton.kubernetes.KubernetesSecretKeyRef.md)

Reference to a key within an existing Kubernetes Secret.

Its fields are described once, on the [KubernetesSecretKeyRef](dev.planton.kubernetes.KubernetesSecretKeyRef.md) page.

### valueFrom

[`ValueFromRef`](dev.planton.shared.foreignkey.v1.ValueFromRef.md)

Reference to another Planton resource's secret output field.
The orchestrator resolves this before invoking IaC modules.

Its fields are described once, on the [ValueFromRef](dev.planton.shared.foreignkey.v1.ValueFromRef.md) page.

### remoteRef

[`SecretEnvRemoteRef`](dev.planton.kubernetes.SecretEnvRemoteRef.md)

Where the value lives in the external-secrets store the pod reads from
(WorkloadPod.secret_delivery.external_secret): the store's key, and the
property within it. Only meaningful when secrets reach the pod through
external-secrets -- the operator reads the value from the store itself,
so it never passes through whoever deploys the workload. On Planton, a
`$secret/<slug>` value in that mode is resolved to this location, never
to the value.

Its fields are described once, on the [SecretEnvRemoteRef](dev.planton.kubernetes.SecretEnvRemoteRef.md) page.

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
- KubernetesStigmer
