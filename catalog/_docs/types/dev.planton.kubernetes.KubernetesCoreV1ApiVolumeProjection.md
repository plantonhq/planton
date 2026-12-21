# KubernetesCoreV1ApiVolumeProjection

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiVolumeProjection` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiVolumeProjection: Projection that may be projected along
with other supported volume types. Exactly one of these fields must be set.

Faithful to upstream core/v1 VolumeProjection.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `secret` | [`KubernetesCoreV1ApiSecretProjection`](dev.planton.kubernetes.KubernetesCoreV1ApiSecretProjection.md) |  |  |  |
| `downwardAPI` | [`KubernetesCoreV1ApiDownwardAPIProjection`](dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIProjection.md) |  |  |  |
| `configMap` | [`KubernetesCoreV1ApiConfigMapProjection`](dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapProjection.md) |  |  |  |
| `serviceAccountToken` | [`KubernetesCoreV1ApiServiceAccountTokenProjection`](dev.planton.kubernetes.KubernetesCoreV1ApiServiceAccountTokenProjection.md) |  |  |  |
| `clusterTrustBundle` | [`KubernetesCoreV1ApiClusterTrustBundleProjection`](dev.planton.kubernetes.KubernetesCoreV1ApiClusterTrustBundleProjection.md) |  |  |  |
| `podCertificate` | [`KubernetesCoreV1ApiPodCertificateProjection`](dev.planton.kubernetes.KubernetesCoreV1ApiPodCertificateProjection.md) |  |  |  |

## Field Details

### secret

[`KubernetesCoreV1ApiSecretProjection`](dev.planton.kubernetes.KubernetesCoreV1ApiSecretProjection.md)

secret information about the secret data to project.

Its fields are described once, on the [KubernetesCoreV1ApiSecretProjection](dev.planton.kubernetes.KubernetesCoreV1ApiSecretProjection.md) page.

### downwardAPI

[`KubernetesCoreV1ApiDownwardAPIProjection`](dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIProjection.md)

downwardAPI information about the downwardAPI data to project.

Its fields are described once, on the [KubernetesCoreV1ApiDownwardAPIProjection](dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIProjection.md) page.

### configMap

[`KubernetesCoreV1ApiConfigMapProjection`](dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapProjection.md)

configMap information about the configMap data to project.

Its fields are described once, on the [KubernetesCoreV1ApiConfigMapProjection](dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapProjection.md) page.

### serviceAccountToken

[`KubernetesCoreV1ApiServiceAccountTokenProjection`](dev.planton.kubernetes.KubernetesCoreV1ApiServiceAccountTokenProjection.md)

serviceAccountToken is information about the serviceAccountToken data to
project.

Its fields are described once, on the [KubernetesCoreV1ApiServiceAccountTokenProjection](dev.planton.kubernetes.KubernetesCoreV1ApiServiceAccountTokenProjection.md) page.

### clusterTrustBundle

[`KubernetesCoreV1ApiClusterTrustBundleProjection`](dev.planton.kubernetes.KubernetesCoreV1ApiClusterTrustBundleProjection.md)

`clusterTrustBundle` allows a pod to access the `.spec.trustBundle` field
of ClusterTrustBundle objects in an auto-updating file.

Alpha, gated by the ClusterTrustBundleProjection feature gate.

ClusterTrustBundle objects can either be selected by name, or by the
combination of signer name and a label selector.

Kubelet performs aggressive normalization of the PEM contents written into
the pod filesystem.  Esoteric PEM features such as inter-block comments and
block headers are stripped.  Certificates are deduplicated. The ordering of
certificates within the file is arbitrary, and Kubelet may change the order
over time.

Its fields are described once, on the [KubernetesCoreV1ApiClusterTrustBundleProjection](dev.planton.kubernetes.KubernetesCoreV1ApiClusterTrustBundleProjection.md) page.

### podCertificate

[`KubernetesCoreV1ApiPodCertificateProjection`](dev.planton.kubernetes.KubernetesCoreV1ApiPodCertificateProjection.md)

Projects an auto-rotating credential bundle (private key and certificate
chain) that the pod can use either as a TLS client or server.

Kubelet generates a private key and uses it to send a PodCertificateRequest
to the named signer.  Once the signer approves the request and issues a
certificate chain, Kubelet writes the key and certificate chain to the pod
filesystem.  The pod does not start until certificates have been issued for
each podCertificate projected volume source in its spec.

Kubelet will begin trying to rotate the certificate at the time indicated
by the signer using the PodCertificateRequest.Status.BeginRefreshAt
timestamp.

Kubelet can write a single file, indicated by the credentialBundlePath
field, or separate files, indicated by the keyPath and certificateChainPath
fields.

The credential bundle is a single file in PEM format.  The first PEM entry
is the private key (in PKCS#8 format), and the remaining PEM entries are
the certificate chain issued by the signer (typically, signers will return
their certificate chain in leaf-to-root order).

Prefer using the credential bundle format, since your application code can
read it atomically.  If you use keyPath and certificateChainPath, your
application must make two separate file reads. If these coincide with a
certificate rotation, it is possible that the private key and leaf
certificate you read may not correspond to each other.  Your application
will need to check for this condition, and re-read until they are
consistent.

The named signer controls chooses the format of the certificate it issues;
consult the signer implementation's documentation to learn how to use the
certificates it issues.

Requires the PodCertificateRequest feature gate and the
certificates.k8s.io/v1beta1 API on the cluster; a cluster without them
drops this field from the pod.

Its fields are described once, on the [KubernetesCoreV1ApiPodCertificateProjection](dev.planton.kubernetes.KubernetesCoreV1ApiPodCertificateProjection.md) page.

## Validation Rules

- `volume_projection.one_source`: Set exactly one of clusterTrustBundle, configMap, downwardAPI, podCertificate, secret, serviceAccountToken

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
