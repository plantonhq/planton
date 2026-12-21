# ExternalSecretsStoreKubernetes

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ExternalSecretsStoreKubernetes` -- described once here; every kind that holds it links to this page.

Remote-Kubernetes-cluster backend: reads Secrets from ANOTHER cluster.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `serverUrl` | `string` |  |  |  |
| `caBundle` | `string` |  |  |  |
| `remoteNamespace` | `string` |  |  |  |
| `token` | `string` (sensitive) |  |  |  |
| `serviceAccountName` | `string \| valueFrom` |  |  | KubernetesServiceAccount (`status.outputs.service_account_name`) |

## Field Details

### serverUrl

`string`

Remote API server URL. Empty = upstream default ("kubernetes.default",
i.e. the local cluster — useful for cross-namespace sync through a
ClusterSecretStore).

### caBundle

`string`

PEM CA bundle to trust the remote API server's certificate.

### remoteNamespace

`string`

Remote namespace to read Secrets from. Empty = upstream default
("default").

### token

`string` · sensitive

Bearer token authenticating to the remote cluster (a remote
ServiceAccount's token). The modules materialize it as a Kubernetes
Secret the store references. Empty = authenticate with the local
ServiceAccount named below.

### serviceAccountName

`string | valueFrom`

Local ServiceAccount whose token authenticates to the remote cluster
(the remote cluster must trust this cluster's OIDC issuer). Accepts a
literal name or a reference to a KubernetesServiceAccount resource's
output.

- references: KubernetesServiceAccount (`status.outputs.service_account_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesServiceAccount, name: <that resource's name>, fieldPath: status.outputs.service_account_name}}

## Validation Rules

- `esostore.kubernetes.one_auth_mode`: Choose ONE authentication mode: a bearer token or a ServiceAccount reference — not both

## Used By

- KubernetesClusterSecretStore
- KubernetesSecretStore
