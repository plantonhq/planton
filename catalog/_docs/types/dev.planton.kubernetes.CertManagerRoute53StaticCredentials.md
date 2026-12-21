# CertManagerRoute53StaticCredentials

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerRoute53StaticCredentials` -- described once here; every kind that holds it links to this page.

Static AWS credentials for Route53.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `accessKeyId` | `string` | yes |  |  |
| `secretAccessKey` | `string` (sensitive) | yes |  |  |

## Field Details

### accessKeyId

`string` · required

AWS access key ID.

- rule: {"required":true}

### secretAccessKey

`string` · required · sensitive

AWS secret access key. Materialized as a Kubernetes Secret by the module.

- rule: {"required":true}

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
