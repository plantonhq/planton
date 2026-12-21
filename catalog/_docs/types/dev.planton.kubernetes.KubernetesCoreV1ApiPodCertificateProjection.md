# KubernetesCoreV1ApiPodCertificateProjection

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPodCertificateProjection` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPodCertificateProjection provides a private key and X.509
certificate in the pod filesystem.

Faithful to upstream core/v1 PodCertificateProjection.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `signerName` | `string` | yes |  |  |
| `keyType` | `string` |  |  |  |
| `maxExpirationSeconds` | `int32` |  |  |  |
| `credentialBundlePath` | `string` |  |  |  |
| `keyPath` | `string` |  |  |  |
| `certificateChainPath` | `string` |  |  |  |
| `userAnnotations` | `map<string, string>` |  |  |  |
| `user` | `int64` |  |  |  |

## Field Details

### signerName

`string` · required

Kubelet's generated CSRs will be addressed to this signer.

- rule: {"string":{"minLen":"1"}}

### keyType

`string`

The type of keypair Kubelet will generate for the pod.

Valid values are "RSA3072", "RSA4096", "ECDSAP256", "ECDSAP384",
"ECDSAP521", and "ED25519".

- rule: {"string":{"in":["RSA3072","RSA4096","ECDSAP256","ECDSAP384","ECDSAP521","ED25519"]}}

### maxExpirationSeconds

`int32` · optional (explicit presence)

maxExpirationSeconds is the maximum lifetime permitted for the certificate.

Kubelet copies this value verbatim into the PodCertificateRequests it
generates for this projection.

If omitted, kube-apiserver will set it to 86400(24 hours). kube-apiserver
will reject values shorter than 3600 (1 hour).  The maximum allowable value
is 7862400 (91 days).

The signer implementation is then free to issue a certificate with any
lifetime *shorter* than MaxExpirationSeconds, but no shorter than 3600
seconds (1 hour).  This constraint is enforced by kube-apiserver.
`kubernetes.io` signers will never issue certificates with a lifetime
longer than 24 hours.

### credentialBundlePath

`string`

Write the credential bundle at this path in the projected volume.

The credential bundle is a single file that contains multiple PEM blocks.
The first PEM block is a PRIVATE KEY block, containing a PKCS#8 private
key.

The remaining blocks are CERTIFICATE blocks, containing the issued
certificate chain from the signer (leaf and any intermediates).

Using credentialBundlePath lets your Pod's application code make a single
atomic read that retrieves a consistent key and certificate chain.  If you
project them to separate files, your application code will need to
additionally check that the leaf certificate was issued to the key.

### keyPath

`string`

Write the key at this path in the projected volume.

Most applications should use credentialBundlePath.  When using keyPath and
certificateChainPath, your application needs to check that the key and leaf
certificate are consistent, because it is possible to read the files
mid-rotation.

### certificateChainPath

`string`

Write the certificate chain at this path in the projected volume.

Most applications should use credentialBundlePath.  When using keyPath and
certificateChainPath, your application needs to check that the key and leaf
certificate are consistent, because it is possible to read the files
mid-rotation.

### userAnnotations

`map<string, string>`

userAnnotations allow pod authors to pass additional information to the
signer implementation.  Kubernetes does not restrict or validate this
metadata in any way.

These values are copied verbatim into the `spec.unverifiedUserAnnotations`
field of the PodCertificateRequest objects that Kubelet creates.

Entries are subject to the same validation as object metadata annotations,
with the addition that all keys must be domain-prefixed. No restrictions
are placed on values, except an overall size limitation on the entire
field.

Signers should document the keys and values they support. Signers should
deny requests that contain keys they do not recognize.

### user

`int64` · optional (explicit presence)

user is Optional: The owner UID of the created file. If specified, the
item-level user field takes precedence over defaultUser. (Alpha) This field
requires the AtomicWriteVolumeUserFields feature gate to be enabled.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesMongodb
- KubernetesStatefulSet
