# CertManagerAcmeSolverSelector

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerAcmeSolverSelector` -- described once here; every kind that holds it links to this page.

Selector scoping a solver to a subset of certificate names.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `dnsZones` | `[]string` |  |  |  |
| `dnsNames` | `[]string` |  |  |  |
| `matchLabels` | `map<string, string>` |  |  |  |

## Field Details

### dnsZones

`[]string`

Match certificates whose names fall under any of these zones
(e.g. "example.com" matches "www.example.com").

### dnsNames

`[]string`

Match exact DNS names (e.g. "api.example.com").

### matchLabels

`map<string, string>`

Match Certificate resources carrying all of these labels.

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
