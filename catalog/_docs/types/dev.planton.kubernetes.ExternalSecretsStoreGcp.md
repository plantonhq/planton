# ExternalSecretsStoreGcp

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.ExternalSecretsStoreGcp` -- described once here; every kind that holds it links to this page.

GCP Secret Manager backend.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `projectId` | `string \| valueFrom` | yes |  | GcpProject (`status.outputs.project_id`) |
| `location` | `string` |  |  |  |
| `serviceAccountName` | `string \| valueFrom` |  |  | KubernetesServiceAccount (`status.outputs.service_account_name`) |
| `serviceAccountNamespace` | `string` |  |  |  |
| `serviceAccountKeyJson` | `string` (sensitive) |  |  |  |

## Field Details

### projectId

`string | valueFrom` · required

GCP project the secrets live in. Accepts a literal project ID or a
reference to a GcpProject resource's output.

containment_exempt: names the project the store READS secrets from —
the store itself lives in the cluster, not the project.

- references: GcpProject (`status.outputs.project_id`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: GcpProject, name: <that resource's name>, fieldPath: status.outputs.project_id}}

### location

`string`

Regional Secret Manager endpoint (e.g. "us-central1") for regional
secrets. Empty = the global endpoint.

### serviceAccountName

`string | valueFrom`

Keyless auth: ServiceAccount whose GKE Workload Identity binding
authorizes the reads. Accepts a literal name or a reference to a
KubernetesServiceAccount resource's output. Leave everything empty for
the operator's ambient identity.

- references: KubernetesServiceAccount (`status.outputs.service_account_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesServiceAccount, name: <that resource's name>, fieldPath: status.outputs.service_account_name}}

### serviceAccountNamespace

`string`

Namespace of service_account_name. Required on a ClusterSecretStore;
defaults to the store's own namespace on a SecretStore.

### serviceAccountKeyJson

`string` · sensitive

Static GCP service-account key (JSON). Prefer keyless — the modules
materialize it as a Kubernetes Secret the store references.

## Validation Rules

- `esostore.gcp.one_auth_mode`: Choose ONE authentication mode: a ServiceAccount reference (keyless) or a service-account key — not both

## Used By

- KubernetesClusterSecretStore
- KubernetesSecretStore
