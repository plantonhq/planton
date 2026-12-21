# WorkloadVolume

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.WorkloadVolume` -- described once here; every kind that holds it links to this page.

WorkloadVolume represents a named volume in a pod that may be accessed by
any container in the pod.

Faithful to upstream core/v1 Volume, with the Pod API's claim-template
metadata on `ephemeral`.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `hostPath` | [`KubernetesCoreV1ApiHostPathVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiHostPathVolumeSource.md) |  |  |  |
| `emptyDir` | [`KubernetesCoreV1ApiEmptyDirVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiEmptyDirVolumeSource.md) |  |  |  |
| `gcePersistentDisk` | [`KubernetesCoreV1ApiGCEPersistentDiskVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiGCEPersistentDiskVolumeSource.md) |  |  |  |
| `awsElasticBlockStore` | [`KubernetesCoreV1ApiAWSElasticBlockStoreVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiAWSElasticBlockStoreVolumeSource.md) |  |  |  |
| `gitRepo` | [`KubernetesCoreV1ApiGitRepoVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiGitRepoVolumeSource.md) |  |  |  |
| `secret` | [`KubernetesCoreV1ApiSecretVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiSecretVolumeSource.md) |  |  |  |
| `nfs` | [`KubernetesCoreV1ApiNFSVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiNFSVolumeSource.md) |  |  |  |
| `iscsi` | [`KubernetesCoreV1ApiISCSIVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiISCSIVolumeSource.md) |  |  |  |
| `glusterfs` | [`KubernetesCoreV1ApiGlusterfsVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiGlusterfsVolumeSource.md) |  |  |  |
| `persistentVolumeClaim` | [`KubernetesCoreV1ApiPersistentVolumeClaimVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimVolumeSource.md) |  |  |  |
| `rbd` | [`KubernetesCoreV1ApiRBDVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiRBDVolumeSource.md) |  |  |  |
| `flexVolume` | [`KubernetesCoreV1ApiFlexVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiFlexVolumeSource.md) |  |  |  |
| `cinder` | [`KubernetesCoreV1ApiCinderVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiCinderVolumeSource.md) |  |  |  |
| `cephfs` | [`KubernetesCoreV1ApiCephFSVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiCephFSVolumeSource.md) |  |  |  |
| `flocker` | [`KubernetesCoreV1ApiFlockerVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiFlockerVolumeSource.md) |  |  |  |
| `downwardAPI` | [`KubernetesCoreV1ApiDownwardAPIVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIVolumeSource.md) |  |  |  |
| `fc` | [`KubernetesCoreV1ApiFCVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiFCVolumeSource.md) |  |  |  |
| `azureFile` | [`KubernetesCoreV1ApiAzureFileVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiAzureFileVolumeSource.md) |  |  |  |
| `configMap` | [`KubernetesCoreV1ApiConfigMapVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapVolumeSource.md) |  |  |  |
| `vsphereVolume` | [`KubernetesCoreV1ApiVsphereVirtualDiskVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiVsphereVirtualDiskVolumeSource.md) |  |  |  |
| `quobyte` | [`KubernetesCoreV1ApiQuobyteVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiQuobyteVolumeSource.md) |  |  |  |
| `azureDisk` | [`KubernetesCoreV1ApiAzureDiskVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiAzureDiskVolumeSource.md) |  |  |  |
| `photonPersistentDisk` | [`KubernetesCoreV1ApiPhotonPersistentDiskVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiPhotonPersistentDiskVolumeSource.md) |  |  |  |
| `projected` | [`KubernetesCoreV1ApiProjectedVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiProjectedVolumeSource.md) |  |  |  |
| `portworxVolume` | [`KubernetesCoreV1ApiPortworxVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiPortworxVolumeSource.md) |  |  |  |
| `scaleIO` | [`KubernetesCoreV1ApiScaleIOVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiScaleIOVolumeSource.md) |  |  |  |
| `storageos` | [`KubernetesCoreV1ApiStorageOSVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiStorageOSVolumeSource.md) |  |  |  |
| `csi` | [`KubernetesCoreV1ApiCSIVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiCSIVolumeSource.md) |  |  |  |
| `ephemeral` | [`WorkloadEphemeralVolumeSource`](dev.planton.kubernetes.WorkloadEphemeralVolumeSource.md) |  |  |  |
| `image` | [`KubernetesCoreV1ApiImageVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiImageVolumeSource.md) |  |  |  |

## Field Details

### name

`string` · required

name of the volume. Must be a DNS_LABEL and unique within the pod. More
info:
https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names

- rule: {"string":{"minLen":"1"}}

### hostPath

[`KubernetesCoreV1ApiHostPathVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiHostPathVolumeSource.md)

hostPath represents a pre-existing file or directory on the host machine
that is directly exposed to the container. This is generally used for
system agents or other privileged things that are allowed to see the host
machine. Most containers will NOT need this. More info:
https://kubernetes.io/docs/concepts/storage/volumes#hostpath mount host
directories as read/write.

Its fields are described once, on the [KubernetesCoreV1ApiHostPathVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiHostPathVolumeSource.md) page.

### emptyDir

[`KubernetesCoreV1ApiEmptyDirVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiEmptyDirVolumeSource.md)

emptyDir represents a temporary directory that shares a pod's lifetime.
More info: https://kubernetes.io/docs/concepts/storage/volumes#emptydir

Its fields are described once, on the [KubernetesCoreV1ApiEmptyDirVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiEmptyDirVolumeSource.md) page.

### gcePersistentDisk

[`KubernetesCoreV1ApiGCEPersistentDiskVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiGCEPersistentDiskVolumeSource.md)

gcePersistentDisk represents a GCE Disk resource that is attached to a
kubelet's host machine and then exposed to the pod. Deprecated:
GCEPersistentDisk is deprecated. All operations for the in-tree
gcePersistentDisk type are redirected to the pd.csi.storage.gke.io CSI
driver. More info:
https://kubernetes.io/docs/concepts/storage/volumes#gcepersistentdisk

Its fields are described once, on the [KubernetesCoreV1ApiGCEPersistentDiskVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiGCEPersistentDiskVolumeSource.md) page.

### awsElasticBlockStore

[`KubernetesCoreV1ApiAWSElasticBlockStoreVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiAWSElasticBlockStoreVolumeSource.md)

awsElasticBlockStore represents an AWS Disk resource that is attached to a
kubelet's host machine and then exposed to the pod. Deprecated:
AWSElasticBlockStore is deprecated. All operations for the in-tree
awsElasticBlockStore type are redirected to the ebs.csi.aws.com CSI driver.
More info:
https://kubernetes.io/docs/concepts/storage/volumes#awselasticblockstore

Its fields are described once, on the [KubernetesCoreV1ApiAWSElasticBlockStoreVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiAWSElasticBlockStoreVolumeSource.md) page.

### gitRepo

[`KubernetesCoreV1ApiGitRepoVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiGitRepoVolumeSource.md)

gitRepo represents a git repository at a particular revision. Deprecated:
GitRepo is deprecated. To provision a container with a git repo, mount an
EmptyDir into an InitContainer that clones the repo using git, then mount
the EmptyDir into the Pod's container.

Its fields are described once, on the [KubernetesCoreV1ApiGitRepoVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiGitRepoVolumeSource.md) page.

### secret

[`KubernetesCoreV1ApiSecretVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiSecretVolumeSource.md)

secret represents a secret that should populate this volume. More info:
https://kubernetes.io/docs/concepts/storage/volumes#secret

Its fields are described once, on the [KubernetesCoreV1ApiSecretVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiSecretVolumeSource.md) page.

### nfs

[`KubernetesCoreV1ApiNFSVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiNFSVolumeSource.md)

nfs represents an NFS mount on the host that shares a pod's lifetime More
info: https://kubernetes.io/docs/concepts/storage/volumes#nfs

Its fields are described once, on the [KubernetesCoreV1ApiNFSVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiNFSVolumeSource.md) page.

### iscsi

[`KubernetesCoreV1ApiISCSIVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiISCSIVolumeSource.md)

iscsi represents an ISCSI Disk resource that is attached to a kubelet's
host machine and then exposed to the pod. More info:
https://kubernetes.io/docs/concepts/storage/volumes/#iscsi

Its fields are described once, on the [KubernetesCoreV1ApiISCSIVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiISCSIVolumeSource.md) page.

### glusterfs

[`KubernetesCoreV1ApiGlusterfsVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiGlusterfsVolumeSource.md)

glusterfs represents a Glusterfs mount on the host that shares a pod's
lifetime. Deprecated: Glusterfs is deprecated and the in-tree glusterfs
type is no longer supported.

Its fields are described once, on the [KubernetesCoreV1ApiGlusterfsVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiGlusterfsVolumeSource.md) page.

### persistentVolumeClaim

[`KubernetesCoreV1ApiPersistentVolumeClaimVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimVolumeSource.md)

persistentVolumeClaimVolumeSource represents a reference to a
PersistentVolumeClaim in the same namespace. More info:
https://kubernetes.io/docs/concepts/storage/persistent-volumes#persistentvolumeclaims

Its fields are described once, on the [KubernetesCoreV1ApiPersistentVolumeClaimVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimVolumeSource.md) page.

### rbd

[`KubernetesCoreV1ApiRBDVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiRBDVolumeSource.md)

rbd represents a Rados Block Device mount on the host that shares a pod's
lifetime. Deprecated: RBD is deprecated and the in-tree rbd type is no
longer supported.

Its fields are described once, on the [KubernetesCoreV1ApiRBDVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiRBDVolumeSource.md) page.

### flexVolume

[`KubernetesCoreV1ApiFlexVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiFlexVolumeSource.md)

flexVolume represents a generic volume resource that is
provisioned/attached using an exec based plugin. Deprecated: FlexVolume is
deprecated. Consider using a CSIDriver instead.

Its fields are described once, on the [KubernetesCoreV1ApiFlexVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiFlexVolumeSource.md) page.

### cinder

[`KubernetesCoreV1ApiCinderVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiCinderVolumeSource.md)

cinder represents a cinder volume attached and mounted on kubelets host
machine. Deprecated: Cinder is deprecated. All operations for the in-tree
cinder type are redirected to the cinder.csi.openstack.org CSI driver. More
info: https://examples.k8s.io/mysql-cinder-pd/README.md

Its fields are described once, on the [KubernetesCoreV1ApiCinderVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiCinderVolumeSource.md) page.

### cephfs

[`KubernetesCoreV1ApiCephFSVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiCephFSVolumeSource.md)

cephFS represents a Ceph FS mount on the host that shares a pod's lifetime.
Deprecated: CephFS is deprecated and the in-tree cephfs type is no longer
supported.

Its fields are described once, on the [KubernetesCoreV1ApiCephFSVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiCephFSVolumeSource.md) page.

### flocker

[`KubernetesCoreV1ApiFlockerVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiFlockerVolumeSource.md)

flocker represents a Flocker volume attached to a kubelet's host machine.
This depends on the Flocker control service being running. Deprecated:
Flocker is deprecated and the in-tree flocker type is no longer supported.

Its fields are described once, on the [KubernetesCoreV1ApiFlockerVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiFlockerVolumeSource.md) page.

### downwardAPI

[`KubernetesCoreV1ApiDownwardAPIVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIVolumeSource.md)

downwardAPI represents downward API about the pod that should populate this
volume.

Its fields are described once, on the [KubernetesCoreV1ApiDownwardAPIVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiDownwardAPIVolumeSource.md) page.

### fc

[`KubernetesCoreV1ApiFCVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiFCVolumeSource.md)

fc represents a Fibre Channel resource that is attached to a kubelet's host
machine and then exposed to the pod.

Its fields are described once, on the [KubernetesCoreV1ApiFCVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiFCVolumeSource.md) page.

### azureFile

[`KubernetesCoreV1ApiAzureFileVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiAzureFileVolumeSource.md)

azureFile represents an Azure File Service mount on the host and bind mount
to the pod. Deprecated: AzureFile is deprecated. All operations for the
in-tree azureFile type are redirected to the file.csi.azure.com CSI driver.

Its fields are described once, on the [KubernetesCoreV1ApiAzureFileVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiAzureFileVolumeSource.md) page.

### configMap

[`KubernetesCoreV1ApiConfigMapVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapVolumeSource.md)

configMap represents a configMap that should populate this volume.

Its fields are described once, on the [KubernetesCoreV1ApiConfigMapVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiConfigMapVolumeSource.md) page.

### vsphereVolume

[`KubernetesCoreV1ApiVsphereVirtualDiskVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiVsphereVirtualDiskVolumeSource.md)

vsphereVolume represents a vSphere volume attached and mounted on kubelets
host machine. Deprecated: VsphereVolume is deprecated. All operations for
the in-tree vsphereVolume type are redirected to the csi.vsphere.vmware.com
CSI driver.

Its fields are described once, on the [KubernetesCoreV1ApiVsphereVirtualDiskVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiVsphereVirtualDiskVolumeSource.md) page.

### quobyte

[`KubernetesCoreV1ApiQuobyteVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiQuobyteVolumeSource.md)

quobyte represents a Quobyte mount on the host that shares a pod's
lifetime. Deprecated: Quobyte is deprecated and the in-tree quobyte type is
no longer supported.

Its fields are described once, on the [KubernetesCoreV1ApiQuobyteVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiQuobyteVolumeSource.md) page.

### azureDisk

[`KubernetesCoreV1ApiAzureDiskVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiAzureDiskVolumeSource.md)

azureDisk represents an Azure Data Disk mount on the host and bind mount to
the pod. Deprecated: AzureDisk is deprecated. All operations for the
in-tree azureDisk type are redirected to the disk.csi.azure.com CSI driver.

Its fields are described once, on the [KubernetesCoreV1ApiAzureDiskVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiAzureDiskVolumeSource.md) page.

### photonPersistentDisk

[`KubernetesCoreV1ApiPhotonPersistentDiskVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiPhotonPersistentDiskVolumeSource.md)

photonPersistentDisk represents a PhotonController persistent disk attached
and mounted on kubelets host machine. Deprecated: PhotonPersistentDisk is
deprecated and the in-tree photonPersistentDisk type is no longer
supported.

Its fields are described once, on the [KubernetesCoreV1ApiPhotonPersistentDiskVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiPhotonPersistentDiskVolumeSource.md) page.

### projected

[`KubernetesCoreV1ApiProjectedVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiProjectedVolumeSource.md)

projected items for all in one resources secrets, configmaps, and downward
API.

Its fields are described once, on the [KubernetesCoreV1ApiProjectedVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiProjectedVolumeSource.md) page.

### portworxVolume

[`KubernetesCoreV1ApiPortworxVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiPortworxVolumeSource.md)

portworxVolume represents a portworx volume attached and mounted on
kubelets host machine. Deprecated: PortworxVolume is deprecated. All
operations for the in-tree portworxVolume type are redirected to the
pxd.portworx.com CSI driver.

Its fields are described once, on the [KubernetesCoreV1ApiPortworxVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiPortworxVolumeSource.md) page.

### scaleIO

[`KubernetesCoreV1ApiScaleIOVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiScaleIOVolumeSource.md)

scaleIO represents a ScaleIO persistent volume attached and mounted on
Kubernetes nodes. Deprecated: ScaleIO is deprecated and the in-tree scaleIO
type is no longer supported.

Its fields are described once, on the [KubernetesCoreV1ApiScaleIOVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiScaleIOVolumeSource.md) page.

### storageos

[`KubernetesCoreV1ApiStorageOSVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiStorageOSVolumeSource.md)

storageOS represents a StorageOS volume attached and mounted on Kubernetes
nodes. Deprecated: StorageOS is deprecated and the in-tree storageos type
is no longer supported.

Its fields are described once, on the [KubernetesCoreV1ApiStorageOSVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiStorageOSVolumeSource.md) page.

### csi

[`KubernetesCoreV1ApiCSIVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiCSIVolumeSource.md)

csi (Container Storage Interface) represents ephemeral storage that is
handled by certain external CSI drivers.

Its fields are described once, on the [KubernetesCoreV1ApiCSIVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiCSIVolumeSource.md) page.

### ephemeral

[`WorkloadEphemeralVolumeSource`](dev.planton.kubernetes.WorkloadEphemeralVolumeSource.md)

ephemeral represents a volume that is handled by a cluster storage driver.
The volume's lifecycle is tied to the pod that defines it - it will be
created before the pod starts, and deleted when the pod is removed.

Use this if: a) the volume is only needed while the pod runs, b) features
of normal volumes like restoring from snapshot or capacity tracking are
needed, c) the storage driver is specified through a storage class, and d)
the storage driver supports dynamic volume provisioning through a
PersistentVolumeClaim (see EphemeralVolumeSource for more information on
the connection between this volume type and PersistentVolumeClaim).

Use PersistentVolumeClaim or one of the vendor-specific APIs for volumes
that persist for longer than the lifecycle of an individual pod.

Use CSI for light-weight local ephemeral volumes if the CSI driver is meant
to be used that way - see the documentation of the driver for more
information.

A pod can use both types of ephemeral volumes and persistent volumes at the
same time.

Its fields are described once, on the [WorkloadEphemeralVolumeSource](dev.planton.kubernetes.WorkloadEphemeralVolumeSource.md) page.

### image

[`KubernetesCoreV1ApiImageVolumeSource`](dev.planton.kubernetes.KubernetesCoreV1ApiImageVolumeSource.md)

image represents an OCI object (a container image or artifact) pulled and
mounted on the kubelet's host machine. The volume is resolved at pod
startup depending on which PullPolicy value is provided:

- Always: the kubelet always attempts to pull the reference. Container
creation will fail If the pull fails. - Never: the kubelet never pulls the
reference and only uses a local image or artifact. Container creation will
fail if the reference isn't present. - IfNotPresent: the kubelet pulls if
the reference isn't already present on disk. Container creation will fail
if the reference isn't present and the pull fails.

The volume gets re-resolved if the pod gets deleted and recreated, which
means that new remote content will become available on pod recreation. A
failure to resolve or pull the image during pod startup will block
containers from starting and may add significant latency. Failures will be
retried using normal volume backoff and will be reported on the pod reason
and message. The types of objects that may be mounted by this volume are
defined by the container runtime implementation on a host machine and at
minimum must include all valid types supported by the container image
field. The OCI object gets mounted in a single directory
(spec.containers[*].volumeMounts.mountPath) by merging the manifest layers
in the same way as for container images. The volume will be mounted
read-only (ro). Sub path mounts for containers are not supported
(spec.containers[*].volumeMounts.subpath) before 1.33. The field
spec.securityContext.fsGroupChangePolicy has no effect on this volume type.

Its fields are described once, on the [KubernetesCoreV1ApiImageVolumeSource](dev.planton.kubernetes.KubernetesCoreV1ApiImageVolumeSource.md) page.

## Validation Rules

- `volume.one_source`: Set at most one of awsElasticBlockStore, azureDisk, azureFile, cephfs, cinder, configMap, csi, downwardAPI, emptyDir, ephemeral, fc, flexVolume, flocker, gcePersistentDisk, gitRepo, glusterfs, hostPath, image, iscsi, nfs, persistentVolumeClaim, photonPersistentDisk, portworxVolume, projected, quobyte, rbd, scaleIO, secret, storageos, vsphereVolume

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
