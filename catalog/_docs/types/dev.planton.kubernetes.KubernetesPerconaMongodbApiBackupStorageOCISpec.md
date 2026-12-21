# KubernetesPerconaMongodbApiBackupStorageOCISpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiBackupStorageOCISpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiBackupStorageOCISpec is an Oracle Cloud
Infrastructure Object Storage bucket. Faithful to upstream
BackupStorageOCISpec. Keyless on OKE through `credentials.type:
okeWorkloadIdentity`.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `region` | `string` | yes |  |  |
| `namespace` | `string` | yes |  |  |
| `bucket` | `string` | yes |  |  |
| `prefix` | `string` |  |  |  |
| `credentials` | [`KubernetesPerconaMongodbApiOCICredentialsSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiOCICredentialsSpec.md) | yes |  |  |
| `retryer` | [`KubernetesPerconaMongodbApiOCIRetryerSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiOCIRetryerSpec.md) |  |  |  |
| `serverSideEncryption` | [`KubernetesPerconaMongodbApiOCIServerSideEncryptionSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiOCIServerSideEncryptionSpec.md) |  |  |  |
| `uploadPartSize` | `int64` |  |  |  |
| `maxObjSizeGB` | `double` |  |  |  |
| `uploadConcurrency` | `int32` |  |  |  |

## Field Details

### region

`string` · required

The bucket's region (`us-ashburn-1`).

- rule: {"string":{"minLen":"1"}}

### namespace

`string` · required

The tenancy's Object Storage namespace.

- rule: {"string":{"minLen":"1"}}

### bucket

`string` · required

The bucket's name.

- rule: {"string":{"minLen":"1"}}

### prefix

`string`

A path inside the bucket that backups go under.

### credentials

[`KubernetesPerconaMongodbApiOCICredentialsSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiOCICredentialsSpec.md) · required

How PBM authenticates.

Its fields are described once, on the [KubernetesPerconaMongodbApiOCICredentialsSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiOCICredentialsSpec.md) page.

- rule: {"required":true}
- rule: A userPrincipal credential reads the API key from a Secret: set secretName.

### retryer

[`KubernetesPerconaMongodbApiOCIRetryerSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiOCIRetryerSpec.md)

How PBM retries failed requests.

Its fields are described once, on the [KubernetesPerconaMongodbApiOCIRetryerSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiOCIRetryerSpec.md) page.

### serverSideEncryption

[`KubernetesPerconaMongodbApiOCIServerSideEncryptionSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiOCIServerSideEncryptionSpec.md)

How the bucket encrypts the backup objects.

Its fields are described once, on the [KubernetesPerconaMongodbApiOCIServerSideEncryptionSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiOCIServerSideEncryptionSpec.md) page.

### uploadPartSize

`int64`

The size, in bytes, of each upload part.

### maxObjSizeGB

`double` · optional (explicit presence)

The largest object PBM writes, in GB.

### uploadConcurrency

`int32`

Parts uploaded in parallel. The OCI SDK advises against raising it: it
can cause 409 responses or timeouts.

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
