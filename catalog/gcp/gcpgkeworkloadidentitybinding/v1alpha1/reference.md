# GcpGkeWorkloadIdentityBinding

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `gcp.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

GcpGkeWorkloadIdentityBindingSpec defines one ADDITIVE IAM grant on a
Google Service Account (GSA): it gives a Kubernetes ServiceAccount (KSA)
the roles/iam.workloadIdentityUser role on that GSA, which is exactly what
GKE Workload Identity needs for the KSA to mint tokens as the GSA — keyless
impersonation, no exported key material.

The IAM member principal is constructed from its parts —
  serviceAccount:<pool-project>.svc.id.goog[<ksa-namespace>/<ksa-name>]
— so a typo'd principal string is impossible by construction. The pool
project is the project that hosts the GKE cluster (every project has one
implicit workload-identity pool named <project>.svc.id.goog).

Completing the workload-identity handshake also requires the KSA to carry
the iam.gke.io/gcp-service-account=<gsa-email> annotation. That annotation
lives on the Kubernetes object and belongs to the workload's own
deployment (chart or manifest) — this component owns only the GCP side.

Additive semantics: this grant merges into the GSA's IAM policy without
touching any other principal's bindings, and removal subtracts only this
exact grant. Every field is immutable, mirroring the underlying API: an
IAM grant has no update — any change replaces the grant atomically.

## Example

```yaml
apiVersion: gcp.planton.dev/v1alpha1
kind: GcpGkeWorkloadIdentityBinding
metadata:
  name: test-wib
spec:
  projectId:
    value: test-gcp-project
  serviceAccountEmail:
    value: test-gsa@test-gcp-project.iam.gserviceaccount.com
  ksaNamespace:
    value: cert-manager
  ksaName:
    value: cert-manager
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.projectId` | `string \| valueFrom` |  |  | GcpProject (`status.outputs.project_id`) |
| `spec.serviceAccountEmail` | `string \| valueFrom` | yes |  | GcpServiceAccount (`status.outputs.email`) |
| `spec.ksaNamespace` | `string \| valueFrom` | yes |  | KubernetesServiceAccount (`status.outputs.namespace`), KubernetesPerconaMongoOperator (`status.outputs.namespace`), KubernetesOpenBao (`status.outputs.namespace`), KubernetesVelero (`status.outputs.namespace`), KubernetesExternalDns (`status.outputs.namespace`), KubernetesCertManager (`status.outputs.namespace`), KubernetesKeda (`status.outputs.namespace`) |
| `spec.ksaName` | `string \| valueFrom` | yes |  | KubernetesServiceAccount (`status.outputs.service_account_name`), KubernetesPerconaMongoOperator (`status.outputs.service_account_name`), KubernetesOpenBao (`status.outputs.backup_service_account_name`), KubernetesOpenBao (`status.outputs.service_account_name`), KubernetesVelero (`status.outputs.service_account_name`), KubernetesExternalDns (`status.outputs.service_account_name`), KubernetesCertManager (`status.outputs.service_account_name`), KubernetesKeda (`status.outputs.operator_service_account_name`) |
| `spec.condition` | `GcpGkeWorkloadIdentityBindingCondition` |  |  |  |
| `spec.condition.title` | `string` | yes |  |  |
| `spec.condition.expression` | `string` | yes |  |  |
| `spec.condition.description` | `string` |  |  |  |

## Field Details

### spec.projectId

`string | valueFrom`

The GCP project that hosts the GKE cluster — and therefore the implicit
workload-identity pool <project>.svc.id.goog the principal lives in.
This may differ from the GSA's own project in cross-project setups; the
GSA's project is derived from its email.
If omitted, the provider's default project is used — the common case
when the cluster lives in the credentials' project.

- references: GcpProject (`status.outputs.project_id`)
- rule: write as {value: <literal>} or {valueFrom: {kind: GcpProject, name: <that resource's name>, fieldPath: status.outputs.project_id}} -- a bare string does not parse

### spec.serviceAccountEmail

`string | valueFrom` · required

The email of the Google Service Account the KSA impersonates. The grant
is attached to THIS service account's IAM policy.
Example: "cert-manager@my-project.iam.gserviceaccount.com"

- references: GcpServiceAccount (`status.outputs.email`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: GcpServiceAccount, name: <that resource's name>, fieldPath: status.outputs.email}} -- a bare string does not parse

### spec.ksaNamespace

`string | valueFrom` · required

Kubernetes namespace of the ServiceAccount running in the cluster. A
KubernetesServiceAccount by default (its `namespace` output); reference
the kind that owns the ServiceAccount, the same one `ksaName` references,
so the principal follows the object instead of a copied name. A literal
is validated as an RFC 1123 label — a typo would otherwise produce a
syntactically valid but permanently broken principal.

- references: KubernetesServiceAccount (`status.outputs.namespace`), KubernetesPerconaMongoOperator (`status.outputs.namespace`), KubernetesOpenBao (`status.outputs.namespace`), KubernetesVelero (`status.outputs.namespace`), KubernetesExternalDns (`status.outputs.namespace`), KubernetesCertManager (`status.outputs.namespace`), KubernetesKeda (`status.outputs.namespace`)
- rule: ksa_namespace must be an RFC 1123 label: lowercase letters, digits and '-', at most 63 characters, starting and ending with a letter or digit.
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesServiceAccount, name: <that resource's name>, fieldPath: status.outputs.namespace}} -- a bare string does not parse

### spec.ksaName

`string | valueFrom` · required

Name of the Kubernetes ServiceAccount. A KubernetesServiceAccount by
default (its `service_account_name` output). A ServiceAccount a kind
creates itself is referenced on that kind: the
KubernetesPerconaMongoOperator's own (`service_account_name`, named by
its chart's naming rule), a KubernetesOpenBao's backup job
(`backup_service_account_name`) or server (`service_account_name`), and
the controllers of KubernetesVelero, KubernetesExternalDns,
KubernetesCertManager and KubernetesKeda. A literal is validated as an
RFC 1123 DNS subdomain (Kubernetes object-name rules).

- references: KubernetesServiceAccount (`status.outputs.service_account_name`), KubernetesPerconaMongoOperator (`status.outputs.service_account_name`), KubernetesOpenBao (`status.outputs.backup_service_account_name`), KubernetesOpenBao (`status.outputs.service_account_name`), KubernetesVelero (`status.outputs.service_account_name`), KubernetesExternalDns (`status.outputs.service_account_name`), KubernetesCertManager (`status.outputs.service_account_name`), KubernetesKeda (`status.outputs.operator_service_account_name`)
- rule: ksa_name must be an RFC 1123 DNS subdomain: lowercase letters, digits, '-' and '.', at most 253 characters, starting and ending with a letter or digit.
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: KubernetesServiceAccount, name: <that resource's name>, fieldPath: status.outputs.service_account_name}} -- a bare string does not parse

### spec.condition

`GcpGkeWorkloadIdentityBindingCondition`

Optional IAM Condition restricting when this grant applies. The
condition is part of the grant's identity: the same grant with and
without a condition are two independent grants that do not interfere.

### spec.condition.title

`string` · required

Short human-readable title identifying the condition's intent,
e.g. "expires-2026-12-31".

- rule: {"required":true,"string":{"maxLen":"100"}}

### spec.condition.expression

`string` · required

The CEL condition expression, e.g.
request.time < timestamp("2027-01-01T00:00:00Z").

- rule: {"required":true}

### spec.condition.description

`string`

Optional longer explanation of what the condition does and why it exists.

- rule: {"string":{"maxLen":"256"}}

## Outputs

Reference an output from another manifest as `valueFrom: {kind: GcpGkeWorkloadIdentityBinding, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.member` | `string` | The IAM member string added to the policy, e.g. "serviceAccount:my-project.svc.id.goog[cert-manager/cert-manager]". |
| `status.outputs.service_account_email` | `string` | The bound GSA email (echoed from spec for convenience). |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.projectId` | GcpProject | `status.outputs.project_id` |
| `spec.serviceAccountEmail` | GcpServiceAccount | `status.outputs.email` |
| `spec.ksaNamespace` | KubernetesServiceAccount | `status.outputs.namespace` |
| `spec.ksaNamespace` | KubernetesPerconaMongoOperator | `status.outputs.namespace` |
| `spec.ksaNamespace` | KubernetesOpenBao | `status.outputs.namespace` |
| `spec.ksaNamespace` | KubernetesVelero | `status.outputs.namespace` |
| `spec.ksaNamespace` | KubernetesExternalDns | `status.outputs.namespace` |
| `spec.ksaNamespace` | KubernetesCertManager | `status.outputs.namespace` |
| `spec.ksaNamespace` | KubernetesKeda | `status.outputs.namespace` |
| `spec.ksaName` | KubernetesServiceAccount | `status.outputs.service_account_name` |
| `spec.ksaName` | KubernetesPerconaMongoOperator | `status.outputs.service_account_name` |
| `spec.ksaName` | KubernetesOpenBao | `status.outputs.backup_service_account_name` |
| `spec.ksaName` | KubernetesOpenBao | `status.outputs.service_account_name` |
| `spec.ksaName` | KubernetesVelero | `status.outputs.service_account_name` |
| `spec.ksaName` | KubernetesExternalDns | `status.outputs.service_account_name` |
| `spec.ksaName` | KubernetesCertManager | `status.outputs.service_account_name` |
| `spec.ksaName` | KubernetesKeda | `status.outputs.operator_service_account_name` |

## See Also

- [Overview](../README.md)
