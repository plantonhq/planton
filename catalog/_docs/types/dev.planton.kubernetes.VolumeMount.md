# VolumeMount

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.VolumeMount` -- described once here; every kind that holds it links to this page.

VolumeMount defines how to mount a volume into a container.
Supports multiple volume types: ConfigMap, Secret, HostPath, EmptyDir, PVC,
and three projected sources: a ServiceAccount token, a ClusterTrustBundle's
CA certificates, and a pod certificate (a kubelet-managed key and X.509
certificate).
At most one volume source per mount. A mount with no source names a volume
defined elsewhere -- a StatefulSet volumeClaimTemplate, or another mount of
the same name that carries the source.

Example usage:
  volumeMounts:
    - name: config
      mountPath: /etc/app/config.yaml
      configMap:
        name: app-config
        key: config.yaml
    - name: logs
      mountPath: /var/log
      hostPath:
        path: /var/log
        type: Directory

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `mountPath` | `string` | yes |  |  |
| `readOnly` | `bool` |  |  |  |
| `subPath` | `string` |  |  |  |
| `subPathExpr` | `string` |  |  |  |
| `mountPropagation` | `string` |  |  |  |
| `recursiveReadOnly` | `string` |  |  |  |
| `bindMountOptions` | `[]string` |  |  |  |
| `configMap` | [`ConfigMapVolumeSource`](dev.planton.kubernetes.ConfigMapVolumeSource.md) |  |  |  |
| `secret` | [`SecretVolumeSource`](dev.planton.kubernetes.SecretVolumeSource.md) |  |  |  |
| `hostPath` | [`HostPathVolumeSource`](dev.planton.kubernetes.HostPathVolumeSource.md) |  |  |  |
| `emptyDir` | [`EmptyDirVolumeSource`](dev.planton.kubernetes.EmptyDirVolumeSource.md) |  |  |  |
| `pvc` | [`PvcVolumeSource`](dev.planton.kubernetes.PvcVolumeSource.md) |  |  |  |
| `serviceAccountToken` | [`ServiceAccountTokenVolumeSource`](dev.planton.kubernetes.ServiceAccountTokenVolumeSource.md) |  |  |  |
| `clusterTrustBundle` | [`ClusterTrustBundleVolumeSource`](dev.planton.kubernetes.ClusterTrustBundleVolumeSource.md) |  |  |  |
| `podCertificate` | [`PodCertificateVolumeSource`](dev.planton.kubernetes.PodCertificateVolumeSource.md) |  |  |  |

## Field Details

### name

`string` · required

Name of the volume mount. Must be unique within the container.
Used to correlate with the volume definition.

- rule: {"required":true}

### mountPath

`string` · required

Path within the container at which the volume should be mounted.
Must be an absolute path.

- rule: {"required":true}

### readOnly

`bool`

Whether the volume should be mounted read-only.
Default is false.

### subPath

`string`

Path within the volume from which the container's volume should be mounted.
Defaults to "" (volume's root).
Useful for mounting a subdirectory of a volume.

### subPathExpr

`string`

Expanded path within the volume from which the container's volume should be
mounted. Behaves similarly to SubPath but environment variable references
$(VAR_NAME) are expanded using the container's environment. Defaults to ""
(volume's root). SubPathExpr and SubPath are mutually exclusive.

### mountPropagation

`string` · optional (explicit presence)

mountPropagation determines how mounts are propagated from the host to
container and the other way around. When not set, MountPropagationNone is
used. This field is beta in 1.10. When RecursiveReadOnly is set to
IfPossible or to Enabled, MountPropagation must be None or unspecified
(which defaults to None).

- rule: {"string":{"in":["None","HostToContainer","Bidirectional"]}}

### recursiveReadOnly

`string` · optional (explicit presence)

`recursiveReadOnly` specifies whether read-only mounts should be handled
recursively.

If ReadOnly is false, this field has no meaning and must be unspecified.

If ReadOnly is true, and this field is set to Disabled, the mount is not
made recursively read-only.  If this field is set to IfPossible, the mount
is made recursively read-only, if it is supported by the container runtime.
If this field is set to Enabled, the mount is made recursively read-only if
it is supported by the container runtime, otherwise the pod will not be
started and an error will be generated to indicate the reason.

If this field is set to IfPossible or Enabled, MountPropagation must be set
to None (or be unspecified, which defaults to None).

If this field is not specified, it is treated as an equivalent of Disabled.

- rule: {"string":{"in":["Disabled","IfPossible","Enabled"]}}

### bindMountOptions

`[]string`

bindMountOptions is the list of additional bind mount options to apply when
mounting this volume into the container. Allowed values are noexec, nodev,
and nosuid. These are Linux mount options and have no effect on Windows
nodes. This field is not supported with image volumes. This is an alpha
field and requires enabling the VolumeBindMountOptions feature gate.

### configMap

[`ConfigMapVolumeSource`](dev.planton.kubernetes.ConfigMapVolumeSource.md)

ConfigMap volume source.
Use this to mount a ConfigMap as a file or directory.

Its fields are described once, on the [ConfigMapVolumeSource](dev.planton.kubernetes.ConfigMapVolumeSource.md) page.

### secret

[`SecretVolumeSource`](dev.planton.kubernetes.SecretVolumeSource.md)

Secret volume source.
Use this to mount a Secret as a file or directory.

Its fields are described once, on the [SecretVolumeSource](dev.planton.kubernetes.SecretVolumeSource.md) page.

### hostPath

[`HostPathVolumeSource`](dev.planton.kubernetes.HostPathVolumeSource.md)

HostPath volume source.
Use this to mount a file or directory from the host node's filesystem.
Common for DaemonSets that need access to node-level resources.

Its fields are described once, on the [HostPathVolumeSource](dev.planton.kubernetes.HostPathVolumeSource.md) page.

### emptyDir

[`EmptyDirVolumeSource`](dev.planton.kubernetes.EmptyDirVolumeSource.md)

EmptyDir volume source.
Use this for temporary storage that is erased when the pod is removed.
Useful for scratch space, caching, or sharing data between containers.

Its fields are described once, on the [EmptyDirVolumeSource](dev.planton.kubernetes.EmptyDirVolumeSource.md) page.

### pvc

[`PvcVolumeSource`](dev.planton.kubernetes.PvcVolumeSource.md)

PersistentVolumeClaim volume source.
Use this to mount an existing PVC.
For StatefulSets, this can reference a volumeClaimTemplate.

Its fields are described once, on the [PvcVolumeSource](dev.planton.kubernetes.PvcVolumeSource.md) page.

### serviceAccountToken

[`ServiceAccountTokenVolumeSource`](dev.planton.kubernetes.ServiceAccountTokenVolumeSource.md)

Projected ServiceAccount token volume source.
Use this to mount a short-lived, audience-bound identity token that the
kubelet issues for the pod's ServiceAccount and rotates automatically.

Its fields are described once, on the [ServiceAccountTokenVolumeSource](dev.planton.kubernetes.ServiceAccountTokenVolumeSource.md) page.

### clusterTrustBundle

[`ClusterTrustBundleVolumeSource`](dev.planton.kubernetes.ClusterTrustBundleVolumeSource.md)

Projected ClusterTrustBundle volume source.
Use this to mount the CA certificates of a ClusterTrustBundle, so the
container can verify servers whose certificates a cluster signer issues
(the Agent Substrate API's, for one). The kubelet keeps the file current
as the bundle rotates, which a hand-copied ConfigMap never does.
Requires the cluster's ClusterTrustBundle and ClusterTrustBundleProjection
features (certificates.k8s.io/v1beta1).
OpenTofu engine: not supported -- the hashicorp/kubernetes provider has
no clusterTrustBundle projection; deploy the workload with the Pulumi
engine (set planton.dev/provisioner to pulumi).

Its fields are described once, on the [ClusterTrustBundleVolumeSource](dev.planton.kubernetes.ClusterTrustBundleVolumeSource.md) page.

- rule: set exactly one of name or signerName
- rule: labelSelector applies only with signerName

### podCertificate

[`PodCertificateVolumeSource`](dev.planton.kubernetes.PodCertificateVolumeSource.md)

Projected pod certificate volume source.
Use this to give the container a private key and an X.509 certificate the
kubelet requests from a signer for the pod and rotates before expiry --
the client certificate a workload presents to an mTLS endpoint (the Agent
Substrate router's TLS listener, for one).
Requires the cluster's PodCertificateRequest feature
(certificates.k8s.io/v1beta1) and a signer controller for signer_name.
OpenTofu engine: not supported -- the hashicorp/kubernetes provider has
no podCertificate projection; deploy the workload with the Pulumi engine
(set planton.dev/provisioner to pulumi).

Its fields are described once, on the [PodCertificateVolumeSource](dev.planton.kubernetes.PodCertificateVolumeSource.md) page.

- rule: keyPath and certificateChainPath are set together

## Validation Rules

- `volume_mount.at_most_one_source`: a volume mount takes at most one source (configMap, secret, hostPath, emptyDir, pvc, serviceAccountToken, clusterTrustBundle or podCertificate)

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesLangfuse
- KubernetesOtelCollector
- KubernetesStatefulSet
