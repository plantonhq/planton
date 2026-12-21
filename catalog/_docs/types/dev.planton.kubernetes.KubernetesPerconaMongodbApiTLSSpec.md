# KubernetesPerconaMongodbApiTLSSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiTLSSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiTLSSpec is the cluster's TLS: the mode clients
and members use and how certificates are issued. Faithful to upstream
TLSSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `mode` | `string` |  |  |  |
| `allowInvalidCertificates` | `bool` |  |  |  |
| `certValidityDuration` | `string` |  |  |  |
| `issuerConf` | [`KubernetesPerconaMongodbApiIssuerReference`](dev.planton.kubernetes.KubernetesPerconaMongodbApiIssuerReference.md) |  |  |  |
| `certManagementPolicy` | `string` |  |  |  |

## Field Details

### mode

`string`

`preferTLS` (the operator's default: members use TLS, clients may connect
without), `requireTLS` (every connection uses TLS), `allowTLS`, or
`disabled` (needs `unsafeFlags.tls`).

### allowInvalidCertificates

`bool` · optional (explicit presence)

Lets members and clients accept certificates that do not validate.
Accepting invalid certificates by default is deprecated upstream and
refused from 1.27.0 unless this is true.

### certValidityDuration

`string`

How long certificates the operator issues are valid, as a Go duration
(`2160h`).

### issuerConf

[`KubernetesPerconaMongodbApiIssuerReference`](dev.planton.kubernetes.KubernetesPerconaMongodbApiIssuerReference.md)

The cert-manager issuer that signs the certificates. Unset, the operator
creates its own CA issuer.

Its fields are described once, on the [KubernetesPerconaMongodbApiIssuerReference](dev.planton.kubernetes.KubernetesPerconaMongodbApiIssuerReference.md) page.

### certManagementPolicy

`string`

`auto` (the operator issues and renews certificates through cert-manager
when the Secrets are missing) or `userProvidedOnly` (only the Secrets you
provide in `secrets.ssl` and `secrets.sslInternal` are used). Needs
crVersion 1.24.0.

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["auto","userProvidedOnly"]}}

## Used By

- KubernetesMongodb
