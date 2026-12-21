# CertManagerSelfSignedConfig

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerSelfSignedConfig` -- described once here; every kind that holds it links to this page.

SelfSigned issuer configuration.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `crlDistributionPoints` | `[]string` |  |  |  |

## Field Details

### crlDistributionPoints

`[]string`

CRL distribution point URLs stamped into issued certificates. Rarely
needed for self-signed use.

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
