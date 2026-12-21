# KubernetesPerconaMongodbApiOCIServerSideEncryptionSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiOCIServerSideEncryptionSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiOCIServerSideEncryptionSpec is how OCI encrypts
the backup objects. Faithful to upstream OCIServerSideEncryptionSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `kmsKeyID` | `string` |  |  |  |
| `secretName` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |

## Field Details

### kmsKeyID

`string`

A Vault key that encrypts the objects.

### secretName

`string | valueFrom`

A Secret holding a customer-provided key under `OCI_SSE_CUSTOMER_KEY`. A
KubernetesSecret by default.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
