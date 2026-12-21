# KubernetesPerconaMongodbApiBackupStorageOSSSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageOSSSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBackupStorageOSSSpec is an Alibaba Cloud OSS
bucket. Faithful to upstream BackupStorageOSSSpec. Key only: PBM needs an
access key. Needs PBM 2.12.0 or later.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `bucket` | `string` |  |  |  |
| `prefix` | `string` |  |  |  |
| `credentialsSecret` | `string \| valueFrom` | yes |  | KubernetesSecret (`status.outputs.secret_name`) |
| `endpointUrl` | `string` |  |  |  |
| `region` | `string` |  |  |  |
| `connectTimeout` | `string` |  |  |  |
| `uploadPartSize` | `int64` |  |  |  |
| `maxUploadParts` | `int32` |  |  |  |
| `retryer` | [`KubernetesPerconaMongodbApiOSSRetryer`](dev.planton.kubernetes.KubernetesPerconaMongodbApiOSSRetryer.md) |  |  |  |
| `serverSideEncryption` | [`KubernetesPerconaMongodbApiOSSServerSideEncryption`](dev.planton.kubernetes.KubernetesPerconaMongodbApiOSSServerSideEncryption.md) |  |  |  |

## Field Details

### bucket

`string`

The bucket's name.

### prefix

`string`

A path inside the bucket that backups go under.

### credentialsSecret

`string | valueFrom` · required

A Secret holding `ALIBABA_ACCESS_KEY_ID` and `ALIBABA_ACCESS_KEY_SECRET`.
A KubernetesSecret by default.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: {"required":true}
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### endpointUrl

`string`

The OSS endpoint for the bucket's region.

### region

`string`

The bucket's region.

### connectTimeout

`string`

How long a connection may take, as a Go duration.

### uploadPartSize

`int64`

The size, in bytes, of each upload part.

### maxUploadParts

`int32`

The most parts one upload may have.

### retryer

[`KubernetesPerconaMongodbApiOSSRetryer`](dev.planton.kubernetes.KubernetesPerconaMongodbApiOSSRetryer.md)

How PBM retries failed requests.

Its fields are described once, on the [KubernetesPerconaMongodbApiOSSRetryer](dev.planton.kubernetes.KubernetesPerconaMongodbApiOSSRetryer.md) page.

### serverSideEncryption

[`KubernetesPerconaMongodbApiOSSServerSideEncryption`](dev.planton.kubernetes.KubernetesPerconaMongodbApiOSSServerSideEncryption.md)

How OSS encrypts the backup objects.

Its fields are described once, on the [KubernetesPerconaMongodbApiOSSServerSideEncryption](dev.planton.kubernetes.KubernetesPerconaMongodbApiOSSServerSideEncryption.md) page.

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
