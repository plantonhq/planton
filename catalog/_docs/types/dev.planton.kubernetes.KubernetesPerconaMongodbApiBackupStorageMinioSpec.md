# KubernetesPerconaMongodbApiBackupStorageMinioSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageMinioSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBackupStorageMinioSpec is a MinIO bucket, or
another S3-compatible store reached through the MinIO client. Faithful to
upstream BackupStorageMinioSpec. The operator requires the endpoint, the
bucket and a credentials Secret.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `bucket` | `string` |  |  |  |
| `prefix` | `string` |  |  |  |
| `region` | `string` |  |  |  |
| `endpointUrl` | `string` |  |  |  |
| `credentialsSecret` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `partSize` | `int64` |  |  |  |
| `insecureSkipTLSVerify` | `bool` |  |  |  |
| `caBundle` | [`KubernetesCoreV1ApiSecretKeySelector`](dev.planton.kubernetes.KubernetesCoreV1ApiSecretKeySelector.md) |  |  |  |
| `forcePathStyle` | `bool` |  |  |  |
| `debugTrace` | `bool` |  |  |  |
| `retryer` | [`KubernetesPerconaMongodbApiMinioRetryer`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMinioRetryer.md) |  |  |  |
| `secure` | `bool` |  |  |  |

## Field Details

### bucket

`string`

The bucket's name.

### prefix

`string`

A path inside the bucket that backups go under.

### region

`string`

The bucket's region.

### endpointUrl

`string`

The store's endpoint, without a scheme (`minio.example.com:9000`).

### credentialsSecret

`string | valueFrom`

A Secret holding keys, under `AWS_ACCESS_KEY_ID` and
`AWS_SECRET_ACCESS_KEY`. A KubernetesSecret by default.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### partSize

`int64`

The size, in bytes, of each upload part.

### insecureSkipTLSVerify

`bool`

Skips TLS verification of the endpoint. Development only.

### caBundle

[`KubernetesCoreV1ApiSecretKeySelector`](dev.planton.kubernetes.KubernetesCoreV1ApiSecretKeySelector.md)

A Secret key holding the CA bundle that signs the endpoint's certificate.

Its fields are described once, on the [KubernetesCoreV1ApiSecretKeySelector](dev.planton.kubernetes.KubernetesCoreV1ApiSecretKeySelector.md) page.

### forcePathStyle

`bool` · optional (explicit presence)

Addresses the bucket by path instead of by host.

### debugTrace

`bool`

Logs every request the client makes.

### retryer

[`KubernetesPerconaMongodbApiMinioRetryer`](dev.planton.kubernetes.KubernetesPerconaMongodbApiMinioRetryer.md)

How PBM retries failed requests.

Its fields are described once, on the [KubernetesPerconaMongodbApiMinioRetryer](dev.planton.kubernetes.KubernetesPerconaMongodbApiMinioRetryer.md) page.

### secure

`bool`

Connects over TLS.

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
