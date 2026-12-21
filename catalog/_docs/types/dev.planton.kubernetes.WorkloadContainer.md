# WorkloadContainer

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.WorkloadContainer` -- described once here; every kind that holds it links to this page.

**WorkloadContainer** is one container of a workload's pod: Kubernetes' own
Container under its own keys, with Planton's envelope for the image, ports,
environment and volume mounts.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` |  |  |  |
| `image` | [`WorkloadContainerImage`](dev.planton.kubernetes.WorkloadContainerImage.md) | yes |  |  |
| `imagePullPolicy` | `string` |  |  |  |
| `command` | `[]string` |  |  |  |
| `args` | `[]string` |  |  |  |
| `workingDir` | `string` |  |  |  |
| `ports` | [`[]WorkloadContainerPort`](dev.planton.kubernetes.WorkloadContainerPort.md) |  |  |  |
| `env` | [`ContainerEnv`](dev.planton.kubernetes.ContainerEnv.md) |  |  |  |
| `resources` | [`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `resizePolicy` | [`[]KubernetesCoreV1ApiContainerResizePolicy`](dev.planton.kubernetes.KubernetesCoreV1ApiContainerResizePolicy.md) |  |  |  |
| `restartPolicy` | `string` |  |  |  |
| `restartPolicyRules` | [`[]KubernetesCoreV1ApiContainerRestartRule`](dev.planton.kubernetes.KubernetesCoreV1ApiContainerRestartRule.md) |  |  |  |
| `volumeMounts` | [`[]VolumeMount`](dev.planton.kubernetes.VolumeMount.md) |  |  |  |
| `volumeDevices` | [`[]KubernetesCoreV1ApiVolumeDevice`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeDevice.md) |  |  |  |
| `livenessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `readinessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `startupProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `lifecycle` | [`KubernetesCoreV1ApiLifecycle`](dev.planton.kubernetes.KubernetesCoreV1ApiLifecycle.md) |  |  |  |
| `terminationMessagePath` | `string` |  |  |  |
| `terminationMessagePolicy` | `string` |  |  |  |
| `securityContext` | [`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) |  |  |  |
| `stdin` | `bool` |  |  |  |
| `stdinOnce` | `bool` |  |  |  |
| `tty` | `bool` |  |  |  |

## Field Details

### name

`string`

The container's name, unique within the pod. Required for sidecars and init
containers (Kubernetes rejects unnamed containers); for the main app container the
module defaults it when omitted, so minimal manifests stay minimal. Must be a valid
DNS label: lowercase alphanumeric and hyphens, starting and ending alphanumeric.

- rule: Container name must be a lowercase DNS label (alphanumeric and hyphens, starting and ending with an alphanumeric character)

### image

[`WorkloadContainerImage`](dev.planton.kubernetes.WorkloadContainerImage.md) · required

The container image, split into repository and tag so deployment pipelines can
inject a freshly built tag without rewriting the whole reference. A container
carries no pull credential of its own: the kubelet pulls every image in a pod
with the pod's pull secrets, so a private registry's login is declared once,
pod-wide — on `pod.image_registries` (the login itself) or `pod.image_pull_secrets`
(a Secret declared beside the workload), or on the ServiceAccount the pod runs as.

Its fields are described once, on the [WorkloadContainerImage](dev.planton.kubernetes.WorkloadContainerImage.md) page.

- rule: Image repo is required — the repository half of the image reference (e.g. "nginx" or "ghcr.io/acme/api")
- rule: Image tag or digest is required — pin a version (e.g. "1.27.1") or an exact build ("sha256:…"); avoid "latest" for anything you intend to roll back
- rule: {"required":true}

### imagePullPolicy

`string` · optional (explicit presence)

Image pull policy. One of Always, Never, IfNotPresent. Defaults to Always
if :latest tag is specified, or IfNotPresent otherwise. Cannot be updated.
More info:
https://kubernetes.io/docs/concepts/containers/images#updating-images

- rule: {"string":{"in":["Always","Never","IfNotPresent"]}}

### command

`[]string`

Entrypoint array. Not executed within a shell. The container image's
ENTRYPOINT is used if this is not provided. Variable references $(VAR_NAME)
are expanded using the container's environment. If a variable cannot be
resolved, the reference in the input string will be unchanged. Double $$
are reduced to a single $, which allows for escaping the $(VAR_NAME)
syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)".
Escaped references will never be expanded, regardless of whether the
variable exists or not. Cannot be updated. More info:
https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell

### args

`[]string`

Arguments to the entrypoint. The container image's CMD is used if this is
not provided. Variable references $(VAR_NAME) are expanded using the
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

[`[]WorkloadContainerPort`](dev.planton.kubernetes.WorkloadContainerPort.md)

Network ports this container exposes. Purely informational to Kubernetes for plain
pod-to-pod traffic, but load-bearing here: named ports are referenced by probes,
and `service_port` drives the Service wiring on kinds that create one
(Deployment, StatefulSet).

Its fields are described once, on the [[]WorkloadContainerPort](dev.planton.kubernetes.WorkloadContainerPort.md) page.

### env

[`ContainerEnv`](dev.planton.kubernetes.ContainerEnv.md)

Environment configuration: plain variables (with Kubernetes-native value sources
and Planton cross-resource references), secret variables (materialized into a
managed Kubernetes Secret), and bulk envFrom imports.

Its fields are described once, on the [ContainerEnv](dev.planton.kubernetes.ContainerEnv.md) page.

### resources

[`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

Compute Resources required by this container. Cannot be updated. More info:
https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### resizePolicy

[`[]KubernetesCoreV1ApiContainerResizePolicy`](dev.planton.kubernetes.KubernetesCoreV1ApiContainerResizePolicy.md)

Resources resize policy for the container. This field cannot be set on
ephemeral containers.

Requires the InPlacePodVerticalScaling feature gate on the cluster; a
cluster without it drops this field from the pod.

Its fields are described once, on the [[]KubernetesCoreV1ApiContainerResizePolicy](dev.planton.kubernetes.KubernetesCoreV1ApiContainerResizePolicy.md) page.

### restartPolicy

`string` · optional (explicit presence)

`restartPolicy` defines the restart behavior of individual containers in a
pod. This overrides the pod-level restart policy. When this field is not
specified, the restart behavior is defined by the Pod's restart policy and
the container type. Additionally, setting the RestartPolicy as "Always" for
the init container will have the following effect: this init container will
be continually restarted on exit until all regular containers have
terminated. Once all regular containers have completed, all init containers
with restartPolicy "Always" will be shut down. This lifecycle differs from
normal init containers and is often referred to as a "sidecar" container.
Although this init container still starts in the init container sequence,
it does not wait for the container to complete before proceeding to the
next init container. Instead, the next init container starts immediately
after this init container is started, or after any startupProbe has
successfully completed.

- rule: {"string":{"in":["Always","Never","OnFailure"]}}

### restartPolicyRules

[`[]KubernetesCoreV1ApiContainerRestartRule`](dev.planton.kubernetes.KubernetesCoreV1ApiContainerRestartRule.md)

Represents a list of rules to be checked to determine if the container
should be restarted on exit. The rules are evaluated in order. Once a rule
matches a container exit condition, the remaining rules are ignored. If no
rule matches the container exit condition, the Container-level restart
policy determines the whether the container is restarted or not.
Constraints on the rules: - At most 20 rules are allowed. - Rules can have
the same action. - Identical rules are not forbidden in validations. When
rules are specified, container MUST set RestartPolicy explicitly even it if
matches the Pod's RestartPolicy.

Requires the ContainerRestartRules feature gate on the cluster; a cluster
without it drops this field from the pod.

Its fields are described once, on the [[]KubernetesCoreV1ApiContainerRestartRule](dev.planton.kubernetes.KubernetesCoreV1ApiContainerRestartRule.md) page.

### volumeMounts

[`[]VolumeMount`](dev.planton.kubernetes.VolumeMount.md)

Volume mounts for this container. Each entry both declares the mount path and
carries its volume source (ConfigMap, Secret, HostPath, EmptyDir, or PVC); the
module derives the pod-level volume list from the union of all containers'
mounts, de-duplicating by name — so two containers sharing an EmptyDir simply
declare the same mount name and source.

Its fields are described once, on the [[]VolumeMount](dev.planton.kubernetes.VolumeMount.md) page.

- rule: a volume mount takes at most one source (configMap, secret, hostPath, emptyDir, pvc, serviceAccountToken, clusterTrustBundle or podCertificate)

### volumeDevices

[`[]KubernetesCoreV1ApiVolumeDevice`](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeDevice.md)

volumeDevices is the list of block devices to be used by the container.

Its fields are described once, on the [[]KubernetesCoreV1ApiVolumeDevice](dev.planton.kubernetes.KubernetesCoreV1ApiVolumeDevice.md) page.

### livenessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

Periodic probe of container liveness. Container will be restarted if the
probe fails. Cannot be updated. More info:
https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### readinessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

Periodic probe of container service readiness. Container will be removed
from service endpoints if the probe fails. Cannot be updated. More info:
https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### startupProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

`startupProbe` indicates that the Pod has successfully initialized. If
specified, no other probes are executed until this completes successfully.
If this probe fails, the Pod will be restarted, just as if the
livenessProbe failed. This can be used to provide different probe
parameters at the beginning of a Pod's lifecycle, when it might take a long
time to load data or warm a cache, than during steady-state operation. This
cannot be updated. More info:
https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### lifecycle

[`KubernetesCoreV1ApiLifecycle`](dev.planton.kubernetes.KubernetesCoreV1ApiLifecycle.md)

Actions that the management system should take in response to container
lifecycle events. Cannot be updated.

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

### securityContext

[`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md)

`securityContext` defines the security options the container should be run
with. If set, the fields of SecurityContext override the equivalent fields
of PodSecurityContext. More info:
https://kubernetes.io/docs/tasks/configure-pod-container/security-context/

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

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
