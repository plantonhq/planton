# KubernetesPerconaMongodbApiOSSServerSideEncryption

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiOSSServerSideEncryption` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiOSSServerSideEncryption is how OSS encrypts the
backup objects. Faithful to upstream OSSServerSideEncryption.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `secretName` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `encryptionMethod` | `string` |  |  |  |
| `encryptionAlgorithm` | `string` |  |  |  |
| `encryptionKeyId` | `string` |  |  |  |

## Field Details

### secretName

`string | valueFrom`

A Secret holding the encryption key settings. A KubernetesSecret by
default.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### encryptionMethod

`string`

The server-side encryption method.

### encryptionAlgorithm

`string`

The encryption algorithm.

### encryptionKeyId

`string`

The KMS key.

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
