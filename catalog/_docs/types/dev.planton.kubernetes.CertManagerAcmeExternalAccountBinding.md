# CertManagerAcmeExternalAccountBinding

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerAcmeExternalAccountBinding` -- described once here; every kind that holds it links to this page.

External Account Binding credentials issued by the CA (outside ACME) that
bind the ACME account to the CA-side customer account.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `keyId` | `string` | yes |  |  |
| `hmacKey` | `string` (sensitive) | yes |  |  |

## Field Details

### keyId

`string` · required

Key identifier issued by the CA.

- rule: {"required":true}

### hmacKey

`string` · required · sensitive

Symmetric MAC key issued by the CA (base64url-encoded, as handed out by
the CA's dashboard). Materialized as a Kubernetes Secret by the module.

- rule: {"required":true}

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
