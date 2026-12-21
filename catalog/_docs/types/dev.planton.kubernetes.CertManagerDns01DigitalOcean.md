# CertManagerDns01DigitalOcean

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerDns01DigitalOcean` -- described once here; every kind that holds it links to this page.

DigitalOcean DNS-01.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `token` | `string` (sensitive) | yes |  |  |

## Field Details

### token

`string` · required · sensitive

DigitalOcean personal access token with write scope. Materialized as a
Kubernetes Secret by the module.

- rule: {"required":true}

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
