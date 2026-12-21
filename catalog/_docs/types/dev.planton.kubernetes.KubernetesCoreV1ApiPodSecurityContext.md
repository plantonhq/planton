# KubernetesCoreV1ApiPodSecurityContext

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiPodSecurityContext` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiPodSecurityContext holds pod-level security attributes and
common container settings. Some fields are also present in
container.securityContext.  Field values of container.securityContext take
precedence over field values of PodSecurityContext.

Faithful to upstream core/v1 PodSecurityContext.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `seLinuxOptions` | [`KubernetesCoreV1ApiSELinuxOptions`](dev.planton.kubernetes.KubernetesCoreV1ApiSELinuxOptions.md) |  |  |  |
| `windowsOptions` | [`KubernetesCoreV1ApiWindowsSecurityContextOptions`](dev.planton.kubernetes.KubernetesCoreV1ApiWindowsSecurityContextOptions.md) |  |  |  |
| `runAsUser` | `int64` |  |  |  |
| `runAsGroup` | `int64` |  |  |  |
| `runAsNonRoot` | `bool` |  |  |  |
| `supplementalGroups` | `[]int64` |  |  |  |
| `supplementalGroupsPolicy` | `string` |  |  |  |
| `fsGroup` | `int64` |  |  |  |
| `sysctls` | [`[]KubernetesCoreV1ApiSysctl`](dev.planton.kubernetes.KubernetesCoreV1ApiSysctl.md) |  |  |  |
| `fsGroupChangePolicy` | `string` |  |  |  |
| `seccompProfile` | [`KubernetesCoreV1ApiSeccompProfile`](dev.planton.kubernetes.KubernetesCoreV1ApiSeccompProfile.md) |  |  |  |
| `appArmorProfile` | [`KubernetesCoreV1ApiAppArmorProfile`](dev.planton.kubernetes.KubernetesCoreV1ApiAppArmorProfile.md) |  |  |  |
| `seLinuxChangePolicy` | `string` |  |  |  |

## Field Details

### seLinuxOptions

[`KubernetesCoreV1ApiSELinuxOptions`](dev.planton.kubernetes.KubernetesCoreV1ApiSELinuxOptions.md)

The SELinux context to be applied to all containers. If unspecified, the
container runtime will allocate a random SELinux context for each
container.  May also be set in SecurityContext.  If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence for that container. Note that this field
cannot be set when spec.os.name is windows.

Its fields are described once, on the [KubernetesCoreV1ApiSELinuxOptions](dev.planton.kubernetes.KubernetesCoreV1ApiSELinuxOptions.md) page.

### windowsOptions

[`KubernetesCoreV1ApiWindowsSecurityContextOptions`](dev.planton.kubernetes.KubernetesCoreV1ApiWindowsSecurityContextOptions.md)

The Windows specific settings applied to all containers. If unspecified,
the options within a container's SecurityContext will be used. If set in
both SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence. Note that this field cannot be set when
spec.os.name is linux.

Its fields are described once, on the [KubernetesCoreV1ApiWindowsSecurityContextOptions](dev.planton.kubernetes.KubernetesCoreV1ApiWindowsSecurityContextOptions.md) page.

### runAsUser

`int64` · optional (explicit presence)

The UID to run the entrypoint of the container process. Defaults to user
specified in image metadata if unspecified. May also be set in
SecurityContext.  If set in both SecurityContext and PodSecurityContext,
the value specified in SecurityContext takes precedence for that container.
Note that this field cannot be set when spec.os.name is windows.

### runAsGroup

`int64` · optional (explicit presence)

The GID to run the entrypoint of the container process. Uses runtime
default if unset. May also be set in SecurityContext.  If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence for that container. Note that this field
cannot be set when spec.os.name is windows.

### runAsNonRoot

`bool` · optional (explicit presence)

Indicates that the container must run as a non-root user. If true, the
Kubelet will validate the image at runtime to ensure that it does not run
as UID 0 (root) and fail to start the container if it does. If unset or
false, no such validation will be performed. May also be set in
SecurityContext.  If set in both SecurityContext and PodSecurityContext,
the value specified in SecurityContext takes precedence.

### supplementalGroups

`[]int64`

A list of groups applied to the first process run in each container, in
addition to the container's primary GID and fsGroup (if specified).  If the
SupplementalGroupsPolicy feature is enabled, the supplementalGroupsPolicy
field determines whether these are in addition to or instead of any group
memberships defined in the container image. If unspecified, no additional
groups are added, though group memberships defined in the container image
may still be used, depending on the supplementalGroupsPolicy field. Note
that this field cannot be set when spec.os.name is windows.

### supplementalGroupsPolicy

`string` · optional (explicit presence)

Defines how supplemental groups of the first container processes are
calculated. Valid values are "Merge" and "Strict". If not specified,
"Merge" is used. (Alpha) Using the field requires the
SupplementalGroupsPolicy feature gate to be enabled and the container
runtime must implement support for this feature. Note that this field
cannot be set when spec.os.name is windows.

- rule: {"string":{"in":["Merge","Strict"]}}

### fsGroup

`int64` · optional (explicit presence)

A special supplemental group that applies to all containers in a pod. Some
volume types allow the Kubelet to change the ownership of that volume to be
owned by the pod:

1. The owning GID will be the FSGroup 2. The setgid bit is set (new files
created in the volume will be owned by FSGroup) 3. The permission bits are
OR'd with rw-rw----.

If unset, the Kubelet will not modify the ownership and permissions of any
volume. Note that this field cannot be set when spec.os.name is windows.

### sysctls

[`[]KubernetesCoreV1ApiSysctl`](dev.planton.kubernetes.KubernetesCoreV1ApiSysctl.md)

`sysctls` hold a list of namespaced sysctls used for the pod. Pods with
unsupported sysctls (by the container runtime) might fail to launch. Note
that this field cannot be set when spec.os.name is windows.

Its fields are described once, on the [[]KubernetesCoreV1ApiSysctl](dev.planton.kubernetes.KubernetesCoreV1ApiSysctl.md) page.

### fsGroupChangePolicy

`string` · optional (explicit presence)

fsGroupChangePolicy defines behavior of changing ownership and permission
of the volume before being exposed inside Pod. This field will only apply
to volume types which support fsGroup based ownership(and permissions). It
will have no effect on ephemeral volume types such as: secret, configmaps
and emptydir. Valid values are "OnRootMismatch" and "Always". If not
specified, "Always" is used. Note that this field cannot be set when
spec.os.name is windows.

- rule: {"string":{"in":["OnRootMismatch","Always"]}}

### seccompProfile

[`KubernetesCoreV1ApiSeccompProfile`](dev.planton.kubernetes.KubernetesCoreV1ApiSeccompProfile.md)

The seccomp options to use by the containers in this pod. Note that this
field cannot be set when spec.os.name is windows.

Its fields are described once, on the [KubernetesCoreV1ApiSeccompProfile](dev.planton.kubernetes.KubernetesCoreV1ApiSeccompProfile.md) page.

- rule: localhostProfile is required when type is Localhost, and must be unset for any other type

### appArmorProfile

[`KubernetesCoreV1ApiAppArmorProfile`](dev.planton.kubernetes.KubernetesCoreV1ApiAppArmorProfile.md)

appArmorProfile is the AppArmor options to use by the containers in this
pod. Note that this field cannot be set when spec.os.name is windows.

Its fields are described once, on the [KubernetesCoreV1ApiAppArmorProfile](dev.planton.kubernetes.KubernetesCoreV1ApiAppArmorProfile.md) page.

### seLinuxChangePolicy

`string` · optional (explicit presence)

seLinuxChangePolicy defines how the container's SELinux label is applied to
all volumes used by the Pod. It has no effect on nodes that do not support
SELinux or to volumes does not support SELinux. Valid values are
"MountOption" and "Recursive".

"Recursive" means relabeling of all files on all Pod volumes by the
container runtime. This may be slow for large volumes, but allows mixing
privileged and unprivileged Pods sharing the same volume on the same node.

"MountOption" mounts all eligible Pod volumes with `-o context` mount
option. This requires all Pods that share the same volume to use the same
SELinux label. It is not possible to share the same volume among privileged
and unprivileged Pods. Eligible volumes are in-tree FibreChannel and iSCSI
volumes, and all CSI volumes whose CSI driver announces SELinux support by
setting spec.seLinuxMount: true in their CSIDriver instance. Other volumes
are always re-labelled recursively.

If not specified, "MountOption" is used.

This field affects only Pods that have SELinux label set, either in
PodSecurityContext or in SecurityContext of all containers.

All Pods that use the same volume should use the same seLinuxChangePolicy,
otherwise some pods can get stuck in ContainerCreating state. Note that
this field cannot be set when spec.os.name is windows.

Requires the SELinuxChangePolicy feature gate on the cluster; a cluster
without it drops this field from the pod.

- rule: {"string":{"in":["Recursive","MountOption"]}}

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesGoFeatureFlag
- KubernetesJob
- KubernetesLangfuse
- KubernetesMongodb
- KubernetesMongodbClusterSync
- KubernetesOtelCollector
- KubernetesPerconaMongoOperator
- KubernetesStatefulSet
