# KubernetesCoreV1ApiEphemeralContainer

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiEphemeralContainer` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiEphemeralContainer: An EphemeralContainer is a temporary
container that you may add to an existing Pod for user-initiated activities
such as debugging. Ephemeral containers have no resource or scheduling
guarantees, and they will not be restarted when they exit or when a Pod is
removed or restarted. The kubelet may evict a Pod if an ephemeral container
causes the Pod to exceed its resource allocation.

To add an ephemeral container, use the ephemeralcontainers subresource of an
existing Pod. Ephemeral containers may not be removed or restarted.

Faithful to upstream core/v1 EphemeralContainer.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `image` | `string` |  |  |  |
| `command` | `[]string` |  |  |  |
| `args` | `[]string` |  |  |  |
| `workingDir` | `string` |  |  |  |
| `ports` | [`[]KubernetesCoreV1ApiContainerPort`](dev.planton.kubernetes.KubernetesCoreV1ApiContainerPort.md) |  |  |  |
| `envFrom` | [`[]KubernetesCoreV1ApiEnvFromSource`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvFromSource.md) |  |  |  |
| `env` | [`[]KubernetesCoreV1ApiEnvVar`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md) |  |  |  |
| `resources` | [`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `resizePolicy` | [`[]KubernetesCoreV1ApiContainerResizePolicy`](dev.planton.kubernetes.KubernetesCoreV1ApiContainerResizePolicy.md) |  |  |  |
| `restartPolicy` | `string` |  |  |  |
| `restartPolicyRules` | [`[]KubernetesCoreV1ApiContainerRestartRule`](dev.planton.kubernetes.KubernetesCoreV1ApiContainerRestartRule.md) |  |  |  |
| `volumeMounts` | [`[]KubernetesCoreV1ApiVolumeMount`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeMount.md) |  |  |  |
| `volumeDevices` | [`[]KubernetesCoreV1ApiVolumeDevice`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeDevice.md) |  |  |  |
| `livenessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `readinessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `startupProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `lifecycle` | [`KubernetesCoreV1ApiLifecycle`](dev.planton.kubernetes.KubernetesCoreV1ApiLifecycle.md) |  |  |  |
| `terminationMessagePath` | `string` |  |  |  |
| `terminationMessagePolicy` | `string` |  |  |  |
| `imagePullPolicy` | `string` |  |  |  |
| `securityContext` | [`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) |  |  |  |
| `stdin` | `bool` |  |  |  |
| `stdinOnce` | `bool` |  |  |  |
| `tty` | `bool` |  |  |  |
| `targetContainerName` | `string` |  |  |  |

## Field Details

### name

`string` · required

`name` of the ephemeral container specified as a DNS_LABEL. This name must
be unique among all containers, init containers and ephemeral containers.

- rule: {"string":{"minLen":"1"}}

### image

`string`

Container image name. More info:
https://kubernetes.io/docs/concepts/containers/images

### command

`[]string`

Entrypoint array. Not executed within a shell. The image's ENTRYPOINT is
used if this is not provided. Variable references $(VAR_NAME) are expanded
using the container's environment. If a variable cannot be resolved, the
reference in the input string will be unchanged. Double $$ are reduced to a
single $, which allows for escaping the $(VAR_NAME) syntax: i.e.
"$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped
references will never be expanded, regardless of whether the variable
exists or not. Cannot be updated. More info:
https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell

### args

`[]string`

Arguments to the entrypoint. The image's CMD is used if this is not
provided. Variable references $(VAR_NAME) are expanded using the
container's environment. If a variable cannot be resolved, the reference in
the input string will be unchanged. Double $$ are reduced to a single $,
which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will
produce the string literal "$(VAR_NAME)". Escaped references will never be
expanded, regardless of whether the variable exists or not. Cannot be
updated. More info:
https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell

### workingDir

`string`

Container's working directory. If not specified, the container runtime's
default will be used, which might be configured in the container image.
Cannot be updated.

### ports

[`[]KubernetesCoreV1ApiContainerPort`](dev.planton.kubernetes.KubernetesCoreV1ApiContainerPort.md)

`ports` are not allowed for ephemeral containers.

Its fields are described once, on the [[]KubernetesCoreV1ApiContainerPort](dev.planton.kubernetes.KubernetesCoreV1ApiContainerPort.md) page.

### envFrom

[`[]KubernetesCoreV1ApiEnvFromSource`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvFromSource.md)

List of sources to populate environment variables in the container. The
keys defined within a source may consist of any printable ASCII characters
except '='. When a key exists in multiple sources, the value associated
with the last source will take precedence. Values defined by an Env with a
duplicate key will take precedence. Cannot be updated.

Its fields are described once, on the [[]KubernetesCoreV1ApiEnvFromSource](dev.planton.kubernetes.KubernetesCoreV1ApiEnvFromSource.md) page.

- rule: Set exactly one of configMapRef, secretRef

### env

[`[]KubernetesCoreV1ApiEnvVar`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md)

List of environment variables to set in the container. Cannot be updated.

Its fields are described once, on the [[]KubernetesCoreV1ApiEnvVar](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md) page.

### resources

[`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

`resources` are not allowed for ephemeral containers. Ephemeral containers
use spare resources already allocated to the pod.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### resizePolicy

[`[]KubernetesCoreV1ApiContainerResizePolicy`](dev.planton.kubernetes.KubernetesCoreV1ApiContainerResizePolicy.md)

Resources resize policy for the container.

Requires the InPlacePodVerticalScaling feature gate on the cluster; a
cluster without it drops this field from the pod.

Its fields are described once, on the [[]KubernetesCoreV1ApiContainerResizePolicy](dev.planton.kubernetes.KubernetesCoreV1ApiContainerResizePolicy.md) page.

### restartPolicy

`string` · optional (explicit presence)

Restart policy for the container to manage the restart behavior of each
container within a pod. You cannot set this field on ephemeral containers.

- rule: {"string":{"in":["Always","Never","OnFailure"]}}

### restartPolicyRules

[`[]KubernetesCoreV1ApiContainerRestartRule`](dev.planton.kubernetes.KubernetesCoreV1ApiContainerRestartRule.md)

Represents a list of rules to be checked to determine if the container
should be restarted on exit. You cannot set this field on ephemeral
containers.

Requires the ContainerRestartRules feature gate on the cluster; a cluster
without it drops this field from the pod.

Its fields are described once, on the [[]KubernetesCoreV1ApiContainerRestartRule](dev.planton.kubernetes.KubernetesCoreV1ApiContainerRestartRule.md) page.

### volumeMounts

[`[]KubernetesCoreV1ApiVolumeMount`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeMount.md)

Pod volumes to mount into the container's filesystem. Subpath mounts are
not allowed for ephemeral containers. Cannot be updated.

Its fields are described once, on the [[]KubernetesCoreV1ApiVolumeMount](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeMount.md) page.

### volumeDevices

[`[]KubernetesCoreV1ApiVolumeDevice`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeDevice.md)

volumeDevices is the list of block devices to be used by the container.

Its fields are described once, on the [[]KubernetesCoreV1ApiVolumeDevice](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeDevice.md) page.

### livenessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

Probes are not allowed for ephemeral containers.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### readinessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

Probes are not allowed for ephemeral containers.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### startupProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

Probes are not allowed for ephemeral containers.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### lifecycle

[`KubernetesCoreV1ApiLifecycle`](dev.planton.kubernetes.KubernetesCoreV1ApiLifecycle.md)

`lifecycle` is not allowed for ephemeral containers.

Its fields are described once, on the [KubernetesCoreV1ApiLifecycle](dev.planton.kubernetes.KubernetesCoreV1ApiLifecycle.md) page.

### terminationMessagePath

`string`

Optional: Path at which the file to which the container's termination
message will be written is mounted into the container's filesystem. Message
written is intended to be brief final status, such as an assertion failure
message. Will be truncated by the node if greater than 4096 bytes. The
total message length across all containers will be limited to 12kb.
Defaults to /dev/termination-log. Cannot be updated.

### terminationMessagePolicy

`string` · optional (explicit presence)

Indicate how the termination message should be populated. File will use the
contents of terminationMessagePath to populate the container status message
on both success and failure. FallbackToLogsOnError will use the last chunk
of container log output if the termination message file is empty and the
container exited with an error. The log output is limited to 2048 bytes or
80 lines, whichever is smaller. Defaults to File. Cannot be updated.

- rule: {"string":{"in":["File","FallbackToLogsOnError"]}}

### imagePullPolicy

`string` · optional (explicit presence)

Image pull policy. One of Always, Never, IfNotPresent. Defaults to Always
if :latest tag is specified, or IfNotPresent otherwise. Cannot be updated.
More info:
https://kubernetes.io/docs/concepts/containers/images#updating-images

- rule: {"string":{"in":["Always","Never","IfNotPresent"]}}

### securityContext

[`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md)

Optional: SecurityContext defines the security options the ephemeral
container should be run with. If set, the fields of SecurityContext
override the equivalent fields of PodSecurityContext.

Its fields are described once, on the [KubernetesCoreV1ApiSecurityContext](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) page.

### stdin

`bool`

Whether this container should allocate a buffer for stdin in the container
runtime. If this is not set, reads from stdin in the container will always
result in EOF. Default is false.

### stdinOnce

`bool`

Whether the container runtime should close the stdin channel after it has
been opened by a single attach. When stdin is true the stdin stream will
remain open across multiple attach sessions. If stdinOnce is set to true,
stdin is opened on container start, is empty until the first client
attaches to stdin, and then remains open and accepts data until the client
disconnects, at which time stdin is closed and remains closed until the
container is restarted. If this flag is false, a container processes that
reads from stdin will never receive an EOF. Default is false.

### tty

`bool`

Whether this container should allocate a TTY for itself, also requires
'stdin' to be true. Default is false.

### targetContainerName

`string`

If set, the name of the container from PodSpec that this ephemeral
container targets. The ephemeral container will be run in the namespaces
(IPC, PID, etc) of this container. If not set then the ephemeral container
uses the namespaces configured in the Pod spec.

The container runtime must implement support for this feature. If the
runtime does not support namespace targeting then the result of setting
this field is undefined.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
