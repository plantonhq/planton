# PodCertificateVolumeSource

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.PodCertificateVolumeSource` -- described once here; every kind that holds it links to this page.

PodCertificateVolumeSource has the kubelet generate a private key, request a
certificate for the pod from a signer, and project both into the container,
rotating them before the certificate expires. The volume is always mounted
read-only.

Example - the Agent Substrate router's client certificate:
  volumeMounts:
    - name: workload-identity
      mountPath: /var/run/podidentity
      readOnly: true
      podCertificate:
        signerName: podidentity.podcert.ate.dev/identity
        keyType: ECDSAP256
        credentialBundlePath: credential-bundle.pem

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

## Field Details

### signerName

`string` · required

The signer the kubelet's certificate requests are addressed to. A
controller for this signer must run in the cluster, or the pod never
starts. The Agent Substrate router's client certificates come from
"podidentity.podcert.ate.dev/identity" (the substrate's
status.outputs.router_client_signer_name).

- rule: {"required":true}

### keyType

`string`

The key pair the kubelet generates: RSA3072, RSA4096, ECDSAP256,
ECDSAP384, ECDSAP521 or ED25519. The signer decides which it accepts.

- rule: keyType must be one of RSA3072, RSA4096, ECDSAP256, ECDSAP384, ECDSAP521, ED25519

### maxExpirationSeconds

`int32` · optional (explicit presence)

The longest lifetime the certificate may have, in seconds (3600 to
7862400). Unset lets the API server choose 86400 (24 hours); the signer
may issue a shorter one, and kubernetes.io signers never exceed 24 hours.

- rule: {"int32":{"lte":7862400,"gte":3600}}

### credentialBundlePath

`string`

File name for the credential bundle -- one file holding the PKCS#8
private key followed by the certificate chain, so the application reads a
consistent pair in one atomic read. Defaults to "credential-bundle.pem"
when no path below is set.

### keyPath

`string`

File name for the private key alone. Set together with
certificate_chain_path; the application must then check the key matches
the leaf certificate, because the two files can be read mid-rotation.

### certificateChainPath

`string`

File name for the certificate chain alone (leaf first). Set together
with key_path.

### userAnnotations

`map<string, string>`

Extra information for the signer, copied into the certificate requests
the kubelet creates. Keys must be domain-prefixed; signers refuse keys
they do not recognize.

## Validation Rules

- `pod_certificate.key_and_chain_paths_together`: keyPath and certificateChainPath are set together

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesLangfuse
- KubernetesOtelCollector
- KubernetesStatefulSet
