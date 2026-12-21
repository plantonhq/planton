# CertManagerDns01Akamai

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerDns01Akamai` -- described once here; every kind that holds it links to this page.

Akamai Edge DNS DNS-01.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `serviceConsumerDomain` | `string` | yes |  |  |
| `clientToken` | `string` (sensitive) | yes |  |  |
| `clientSecret` | `string` (sensitive) | yes |  |  |
| `accessToken` | `string` (sensitive) | yes |  |  |

## Field Details

### serviceConsumerDomain

`string` · required

Akamai API service consumer domain (from the API client credentials).

- rule: {"required":true}

### clientToken

`string` · required · sensitive

Akamai API client token. Materialized as a Kubernetes Secret by the module.

- rule: {"required":true}

### clientSecret

`string` · required · sensitive

Akamai API client secret. Materialized as a Kubernetes Secret by the module.

- rule: {"required":true}

### accessToken

`string` · required · sensitive

Akamai API access token. Materialized as a Kubernetes Secret by the module.

- rule: {"required":true}

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
