# KubernetesWorkloadIdentity

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesWorkloadIdentity` -- described once here; every kind that holds it links to this page.

Shared workload-identity types used by every Kubernetes kind that binds a
Kubernetes ServiceAccount to a cloud identity for keyless (credential-free)
authentication to cloud APIs. Kubernetes is a dual provider: a component runs IN a
host environment (EKS, GKE, AKS, ...) and often talks TO a cloud API (DNS, secret
stores, KMS, object storage). Workload identity is the mechanism that makes the
second half keyless — the cluster's OIDC issuer vouches for the ServiceAccount and
the cloud exchanges that token for cloud credentials.

One shape, every kind: any kind whose pods need cloud access embeds
`KubernetesWorkloadIdentity` instead of redefining a per-cloud message. The IaC
modules translate the selected arm into the ServiceAccount annotations each cloud's
webhook/agent expects:

  | Cloud | ServiceAccount annotation                       | Mechanism |
  |-------|--------------------------------------------------|-----------|
  | GKE   | iam.gke.io/gcp-service-account: <email>          | GKE Workload Identity |
  | EKS   | eks.amazonaws.com/role-arn: <role-arn>           | IRSA (IAM Roles for Service Accounts) |
  | AKS   | azure.workload.identity/client-id: <client-id>   | Azure AD Workload Identity |

The cloud-side half (IAM binding / trust policy / federated credential) is owned by
the referenced cloud identity resource, which is why every arm is a StringValueOrRef:
in an infra chart the cluster, the cloud identity, and the Kubernetes component
deploy in one run, with the identity handle flowing in as a reference.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `gke` | [`KubernetesWorkloadIdentityGke`](dev.planton.kubernetes.KubernetesWorkloadIdentityGke.md) |  |  |  |
| `eks` | [`KubernetesWorkloadIdentityEksIrsa`](dev.planton.kubernetes.KubernetesWorkloadIdentityEksIrsa.md) |  |  |  |
| `aks` | [`KubernetesWorkloadIdentityAks`](dev.planton.kubernetes.KubernetesWorkloadIdentityAks.md) |  |  |  |

## Field Details

### gke

[`KubernetesWorkloadIdentityGke`](dev.planton.kubernetes.KubernetesWorkloadIdentityGke.md)

GKE Workload Identity: annotate the ServiceAccount with a GCP service account email.

Its fields are described once, on the [KubernetesWorkloadIdentityGke](dev.planton.kubernetes.KubernetesWorkloadIdentityGke.md) page.

### eks

[`KubernetesWorkloadIdentityEksIrsa`](dev.planton.kubernetes.KubernetesWorkloadIdentityEksIrsa.md)

EKS IRSA: annotate the ServiceAccount with an AWS IAM role ARN.

Its fields are described once, on the [KubernetesWorkloadIdentityEksIrsa](dev.planton.kubernetes.KubernetesWorkloadIdentityEksIrsa.md) page.

### aks

[`KubernetesWorkloadIdentityAks`](dev.planton.kubernetes.KubernetesWorkloadIdentityAks.md)

Azure AD Workload Identity: annotate the ServiceAccount with an Entra application
(or user-assigned managed identity) client ID.

Its fields are described once, on the [KubernetesWorkloadIdentityAks](dev.planton.kubernetes.KubernetesWorkloadIdentityAks.md) page.

## Used By

- KubernetesCertManager
- KubernetesExternalDns
- KubernetesExternalSecretsOperator
- KubernetesLangfuse
- KubernetesOpenBao
- KubernetesPerconaMongoOperator
- KubernetesPostgres
- KubernetesServiceAccount
