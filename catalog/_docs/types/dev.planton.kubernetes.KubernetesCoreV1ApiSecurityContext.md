# KubernetesCoreV1ApiSecurityContext

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiSecurityContext holds security configuration that will be
applied to a container. Some fields are present in both SecurityContext and
PodSecurityContext.  When both are set, the values in SecurityContext take
precedence.

Faithful to upstream core/v1 SecurityContext.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `capabilities` | [`KubernetesCoreV1ApiCapabilities`](dev.planton.kubernetes.KubernetesCoreV1ApiCapabilities.md) |  |  |  |
| `privileged` | `bool` |  |  |  |
| `seLinuxOptions` | [`KubernetesCoreV1ApiSELinuxOptions`](dev.planton.kubernetes.KubernetesCoreV1ApiSELinuxOptions.md) |  |  |  |
| `windowsOptions` | [`KubernetesCoreV1ApiWindowsSecurityContextOptions`](dev.planton.kubernetes.KubernetesCoreV1ApiWindowsSecurityContextOptions.md) |  |  |  |
| `runAsUser` | `int64` |  |  |  |
| `runAsGroup` | `int64` |  |  |  |
| `runAsNonRoot` | `bool` |  |  |  |
| `readOnlyRootFilesystem` | `bool` |  |  |  |
| `allowPrivilegeEscalation` | `bool` |  |  |  |
| `procMount` | `string` |  |  |  |
| `seccompProfile` | [`KubernetesCoreV1ApiSeccompProfile`](dev.planton.kubernetes.KubernetesCoreV1ApiSeccompProfile.md) |  |  |  |
| `appArmorProfile` | [`KubernetesCoreV1ApiAppArmorProfile`](dev.planton.kubernetes.KubernetesCoreV1ApiAppArmorProfile.md) |  |  |  |

## Field Details

### capabilities

[`KubernetesCoreV1ApiCapabilities`](dev.planton.kubernetes.KubernetesCoreV1ApiCapabilities.md)

The capabilities to add/drop when running containers. Defaults to the
default set of capabilities granted by the container runtime. Note that
this field cannot be set when spec.os.name is windows.

Its fields are described once, on the [KubernetesCoreV1ApiCapabilities](dev.planton.kubernetes.KubernetesCoreV1ApiCapabilities.md) page.

### privileged

`bool` · optional (explicit presence)

Run container in privileged mode. Processes in privileged containers are
essentially equivalent to root on the host. Defaults to false. Note that
this field cannot be set when spec.os.name is windows.

### seLinuxOptions

[`KubernetesCoreV1ApiSELinuxOptions`](dev.planton.kubernetes.KubernetesCoreV1ApiSELinuxOptions.md)

The SELinux context to be applied to the container. If unspecified, the
container runtime will allocate a random SELinux context for each
container.  May also be set in PodSecurityContext.  If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence. Note that this field cannot be set when
spec.os.name is windows.

Its fields are described once, on the [KubernetesCoreV1ApiSELinuxOptions](dev.planton.kubernetes.KubernetesCoreV1ApiSELinuxOptions.md) page.

### windowsOptions

[`KubernetesCoreV1ApiWindowsSecurityContextOptions`](dev.planton.kubernetes.KubernetesCoreV1ApiWindowsSecurityContextOptions.md)

The Windows specific settings applied to all containers. If unspecified,
the options from the PodSecurityContext will be used. If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence. Note that this field cannot be set when
spec.os.name is linux.

Its fields are described once, on the [KubernetesCoreV1ApiWindowsSecurityContextOptions](dev.planton.kubernetes.KubernetesCoreV1ApiWindowsSecurityContextOptions.md) page.

### runAsUser

`int64` · optional (explicit presence)

The UID to run the entrypoint of the container process. Defaults to user
specified in image metadata if unspecified. May also be set in
PodSecurityContext.  If set in both SecurityContext and PodSecurityContext,
the value specified in SecurityContext takes precedence. Note that this
field cannot be set when spec.os.name is windows.

### runAsGroup

`int64` · optional (explicit presence)

The GID to run the entrypoint of the container process. Uses runtime
default if unset. May also be set in PodSecurityContext.  If set in both
SecurityContext and PodSecurityContext, the value specified in
SecurityContext takes precedence. Note that this field cannot be set when
spec.os.name is windows.

### runAsNonRoot

`bool` · optional (explicit presence)

Indicates that the container must run as a non-root user. If true, the
Kubelet will validate the image at runtime to ensure that it does not run
as UID 0 (root) and fail to start the container if it does. If unset or
false, no such validation will be performed. May also be set in
PodSecurityContext.  If set in both SecurityContext and PodSecurityContext,
the value specified in SecurityContext takes precedence.

### readOnlyRootFilesystem

`bool` · optional (explicit presence)

Whether this container has a read-only root filesystem. Default is false.
Note that this field cannot be set when spec.os.name is windows.

### allowPrivilegeEscalation

`bool` · optional (explicit presence)

`allowPrivilegeEscalation` controls whether a process can gain more
privileges than its parent process. This bool directly controls if the
no_new_privs flag will be set on the container process.
AllowPrivilegeEscalation is true always when the container is: 1) run as
Privileged 2) has CAP_SYS_ADMIN Note that this field cannot be set when
spec.os.name is windows.

### procMount

`string` · optional (explicit presence)

procMount denotes the type of proc mount to use for the containers. The
default value is Default which uses the container runtime defaults for
readonly paths and masked paths. Note that this field cannot be set when
spec.os.name is windows.

- rule: {"string":{"in":["Default","Unmasked"]}}

### seccompProfile

[`KubernetesCoreV1ApiSeccompProfile`](dev.planton.kubernetes.KubernetesCoreV1ApiSeccompProfile.md)

The seccomp options to use by this container. If seccomp options are
provided at both the pod & container level, the container options override
the pod options. Note that this field cannot be set when spec.os.name is
windows.

Its fields are described once, on the [KubernetesCoreV1ApiSeccompProfile](dev.planton.kubernetes.KubernetesCoreV1ApiSeccompProfile.md) page.

- rule: localhostProfile is required when type is Localhost, and must be unset for any other type

### appArmorProfile

[`KubernetesCoreV1ApiAppArmorProfile`](dev.planton.kubernetes.KubernetesCoreV1ApiAppArmorProfile.md)

appArmorProfile is the AppArmor options to use by this container. If set,
this profile overrides the pod's appArmorProfile. Note that this field
cannot be set when spec.os.name is windows.

Its fields are described once, on the [KubernetesCoreV1ApiAppArmorProfile](dev.planton.kubernetes.KubernetesCoreV1ApiAppArmorProfile.md) page.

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
- KubernetesPerconaMongoOperator
- KubernetesStatefulSet
