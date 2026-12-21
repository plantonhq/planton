# KubernetesWorkloadIdentityGke

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesWorkloadIdentityGke` -- described once here; every kind that holds it links to this page.

KubernetesWorkloadIdentityGke binds a Kubernetes ServiceAccount to a GCP service
account via GKE Workload Identity. The GCP side must carry a
roles/iam.workloadIdentityUser binding for member
"serviceAccount:<project>.svc.id.goog[<namespace>/<ksa-name>]".

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `serviceAccountEmail` | `string \| valueFrom` | yes |  | GcpServiceAccount (`status.outputs.email`) |

## Field Details

### serviceAccountEmail

`string | valueFrom` · required

GCP service account email, e.g. "dns-manager@my-project.iam.gserviceaccount.com".
Applied as the `iam.gke.io/gcp-service-account` annotation. Accepts a literal
email or a reference to a GcpServiceAccount resource's output.

- references: GcpServiceAccount (`status.outputs.email`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: GcpServiceAccount, name: <that resource's name>, fieldPath: status.outputs.email}}

## Used By

- KubernetesCertManager
- KubernetesExternalDns
- KubernetesExternalSecretsOperator
- KubernetesLangfuse
- KubernetesOpenBao
- KubernetesPerconaMongoOperator
- KubernetesPostgres
- KubernetesServiceAccount
