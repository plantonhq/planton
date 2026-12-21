# CertManagerDns01GcpCloudDns

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerDns01GcpCloudDns` -- described once here; every kind that holds it links to this page.

Google Cloud DNS DNS-01. Keyless path: leave service_account_key empty and
configure GKE Workload Identity on the KubernetesCertManager controller.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `projectId` | `string` | yes |  |  |
| `hostedZoneName` | `string` |  |  |  |
| `serviceAccountKeyJson` | `string` (sensitive) |  |  |  |

## Field Details

### projectId

`string` · required

GCP project ID containing the Cloud DNS zone.

- rule: {"required":true}

### hostedZoneName

`string`

Cloud DNS zone name. Optional: when empty, cert-manager discovers the
zone from the record name.

### serviceAccountKeyJson

`string` · sensitive

GCP service account key JSON (static auth). Materialized as a Kubernetes
Secret by the module. Leave empty for keyless (Workload Identity) auth —
the strongly preferred path.

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
