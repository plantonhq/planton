# KubernetesPrometheusOperatorApiSecretKeySelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiSecretKeySelector` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiSecretKeySelector selects one key of a
Kubernetes Secret in the monitor's own namespace. Faithful to upstream
core/v1 SecretKeySelector.

The operator reads the Secret when it builds the Prometheus configuration.
When the Secret or the key is missing and `optional` is false, the operator
skips the whole monitor (it scrapes nothing and only the operator's log says
why), so reference the KubernetesSecret that holds the value rather than
typing its name.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `key` | `string` | yes |  |  |
| `optional` | `bool` |  |  |  |

## Field Details

### name

`string | valueFrom` · required

Name of the Secret, in the monitor's namespace. Defaults to a
KubernetesSecret foreign key (its secret_name output); pass the literal
name with `value:` for a Secret Planton does not manage. Upstream allows an
empty name for backwards compatibility only and calls it "almost
certainly wrong", so a name is required here.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### key

`string` · required

The key within the Secret's data whose value is used ("token",
"password", "ca.crt").

- rule: {"string":{"minLen":"1","maxLen":"253","pattern":"^[-._a-zA-Z0-9]+$"}}

### optional

`bool`

When true, a missing Secret or key is tolerated instead of making the
operator skip the monitor. Leave it false for credentials: a scrape
without its credentials fails anyway, and false makes the operator say so.

## Used By

- KubernetesPodMonitor
- KubernetesServiceMonitor
