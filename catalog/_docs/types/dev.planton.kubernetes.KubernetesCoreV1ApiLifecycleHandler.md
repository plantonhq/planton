# KubernetesCoreV1ApiLifecycleHandler

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiLifecycleHandler` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiLifecycleHandler defines a specific action that should be
taken in a lifecycle hook. One and only one of the fields, except TCPSocket
must be specified.

Faithful to upstream core/v1 LifecycleHandler.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `exec` | [`KubernetesCoreV1ApiExecAction`](dev.planton.kubernetes.KubernetesCoreV1ApiExecAction.md) |  |  |  |
| `httpGet` | [`KubernetesCoreV1ApiHTTPGetAction`](dev.planton.kubernetes.KubernetesCoreV1ApiHTTPGetAction.md) |  |  |  |
| `tcpSocket` | [`KubernetesCoreV1ApiTCPSocketAction`](dev.planton.kubernetes.KubernetesCoreV1ApiTCPSocketAction.md) |  |  |  |
| `sleep` | [`KubernetesCoreV1ApiSleepAction`](dev.planton.kubernetes.KubernetesCoreV1ApiSleepAction.md) |  |  |  |

## Field Details

### exec

[`KubernetesCoreV1ApiExecAction`](dev.planton.kubernetes.KubernetesCoreV1ApiExecAction.md)

`exec` specifies a command to execute in the container.

Its fields are described once, on the [KubernetesCoreV1ApiExecAction](dev.planton.kubernetes.KubernetesCoreV1ApiExecAction.md) page.

### httpGet

[`KubernetesCoreV1ApiHTTPGetAction`](dev.planton.kubernetes.KubernetesCoreV1ApiHTTPGetAction.md)

`httpGet` specifies an HTTP GET request to perform.

Its fields are described once, on the [KubernetesCoreV1ApiHTTPGetAction](dev.planton.kubernetes.KubernetesCoreV1ApiHTTPGetAction.md) page.

### tcpSocket

[`KubernetesCoreV1ApiTCPSocketAction`](dev.planton.kubernetes.KubernetesCoreV1ApiTCPSocketAction.md)

Deprecated. TCPSocket is NOT supported as a LifecycleHandler and kept for
backward compatibility. There is no validation of this field and lifecycle
hooks will fail at runtime when it is specified.

Its fields are described once, on the [KubernetesCoreV1ApiTCPSocketAction](dev.planton.kubernetes.KubernetesCoreV1ApiTCPSocketAction.md) page.

### sleep

[`KubernetesCoreV1ApiSleepAction`](dev.planton.kubernetes.KubernetesCoreV1ApiSleepAction.md)

`sleep` represents a duration that the container should sleep.

Its fields are described once, on the [KubernetesCoreV1ApiSleepAction](dev.planton.kubernetes.KubernetesCoreV1ApiSleepAction.md) page.

## Validation Rules

- `lifecycle_handler.one_source`: Set exactly one of exec, httpGet, sleep, tcpSocket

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
