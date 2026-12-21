# CertManagerDns01Route53

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerDns01Route53` -- described once here; every kind that holds it links to this page.

AWS Route53 DNS-01. Three authentication paths, in order of preference:
ambient (leave static_credentials and service_account empty — uses the
cert-manager controller's identity, i.e. EKS IRSA configured on
KubernetesCertManager.workload_identity), a dedicated per-issuer
ServiceAccount token (fine-grained IRSA without changing the controller
identity), or static access keys.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `region` | `string` | yes |  |  |
| `hostedZoneId` | `string` |  |  |  |
| `assumeRoleArn` | `string` |  |  |  |
| `staticCredentials` | [`CertManagerRoute53StaticCredentials`](dev.planton.kubernetes.CertManagerRoute53StaticCredentials.md) |  |  |  |
| `serviceAccount` | [`CertManagerRoute53ServiceAccountAuth`](dev.planton.kubernetes.CertManagerRoute53ServiceAccountAuth.md) |  |  |  |

## Field Details

### region

`string` · required

AWS region hosting Route53 API calls (e.g. "us-east-1").

- rule: {"required":true}

### hostedZoneId

`string`

Route53 hosted zone ID (e.g. "Z2E9THH2A..."). Optional: when empty,
cert-manager discovers the zone by name — set it to disambiguate when
multiple zones share a domain name (public + private split-horizon).

### assumeRoleArn

`string`

IAM role ARN to assume (via STS) before touching Route53 — the
cross-account pattern: the base identity (ambient or static) must be
allowed to sts:AssumeRole this role.

### staticCredentials

[`CertManagerRoute53StaticCredentials`](dev.planton.kubernetes.CertManagerRoute53StaticCredentials.md)

Static AWS access keys. Leave unset for keyless (IRSA / ambient) auth.

Its fields are described once, on the [CertManagerRoute53StaticCredentials](dev.planton.kubernetes.CertManagerRoute53StaticCredentials.md) page.

### serviceAccount

[`CertManagerRoute53ServiceAccountAuth`](dev.planton.kubernetes.CertManagerRoute53ServiceAccountAuth.md)

Dedicated ServiceAccount whose projected token authenticates to AWS —
per-issuer IRSA. The ServiceAccount must exist in the cert-manager
namespace and carry the eks.amazonaws.com/role-arn annotation
(compose it with a KubernetesServiceAccount resource).

Its fields are described once, on the [CertManagerRoute53ServiceAccountAuth](dev.planton.kubernetes.CertManagerRoute53ServiceAccountAuth.md) page.

## Validation Rules

- `route53.single_auth`: Configure at most one Route53 authentication path — static_credentials or service_account; leave both empty for ambient (IRSA on the cert-manager controller) authentication

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
