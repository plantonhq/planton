# KubernetesPerconaMongodbApiS3ServiceSideEncryption

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiS3ServiceSideEncryption` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiS3ServiceSideEncryption is how S3 encrypts the
backup objects. Faithful to upstream S3ServiceSideEncryption.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `sseAlgorithm` | `string` |  |  |  |
| `kmsKeyID` | `string` |  |  |  |
| `sseCustomerAlgorithm` | `string` |  |  |  |
| `sseCustomerKey` | `string` (sensitive) |  |  |  |

## Field Details

### sseAlgorithm

`string`

Server-managed encryption: `AES256` or `aws:kms`.

### kmsKeyID

`string`

The KMS key for `aws:kms`. Also read from the `sse` Secret's
`KMS_KEY_ID`.

### sseCustomerAlgorithm

`string`

Customer-provided key encryption (SSE-C): `AES256` for Amazon S3.

### sseCustomerKey

`string` · sensitive

The SSE-C key, base64-encoded. Prefer the `sse` Secret's
`SSE_CUSTOMER_KEY`, which keeps it out of the object.

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
