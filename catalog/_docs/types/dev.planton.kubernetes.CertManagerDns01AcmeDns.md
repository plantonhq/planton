# CertManagerDns01AcmeDns

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerDns01AcmeDns` -- described once here; every kind that holds it links to this page.

ACME-DNS (https://github.com/joohoi/acme-dns) DNS-01 — a minimal
self-hosted DNS server purpose-built for ACME challenges, the pattern for
environments whose primary DNS cannot be automated safely.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `host` | `string` | yes |  |  |
| `accountJson` | `string` (sensitive) | yes |  |  |

## Field Details

### host

`string` · required

URL of the acme-dns server.

- rule: {"required":true}

### accountJson

`string` · required · sensitive

acme-dns account registration JSON (the response from the /register
endpoint, keyed by domain). Materialized as a Kubernetes Secret by the
module.

- rule: {"required":true}

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
