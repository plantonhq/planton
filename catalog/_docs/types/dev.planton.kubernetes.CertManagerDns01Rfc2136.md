# CertManagerDns01Rfc2136

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerDns01Rfc2136` -- described once here; every kind that holds it links to this page.

RFC 2136 (dynamic DNS update) DNS-01 — for BIND and other standards-
compliant authoritative servers, the self-hosted/datacenter path.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `nameserver` | `string` | yes |  |  |
| `tsigKeyName` | `string` |  |  |  |
| `tsigAlgorithm` | `string` |  |  |  |
| `tsigSecret` | `string` (sensitive) |  |  |  |

## Field Details

### nameserver

`string` · required

Authoritative DNS server address ("host" or "host:port"; IP required by
upstream for the host part).

- rule: {"required":true}

### tsigKeyName

`string`

TSIG key name, as configured on the DNS server. Required together with
tsig_secret for authenticated updates.

### tsigAlgorithm

`string`

TSIG algorithm (e.g. "HMACSHA256", "HMACSHA512"). Defaults upstream to
HMACMD5; set explicitly to match the server key.

### tsigSecret

`string` · sensitive

TSIG shared secret. Materialized as a Kubernetes Secret by the module.

## Validation Rules

- `rfc2136.tsig_pair`: tsig_key_name and tsig_secret must be set together (both or neither) — a TSIG key name without its secret (or vice versa) cannot authenticate updates

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
