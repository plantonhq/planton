# KubernetesCoreV1ApiLifecycle

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiLifecycle` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiLifecycle describes actions that the management system
should take in response to container lifecycle events. For the PostStart and
PreStop lifecycle handlers, management of the container blocks until the
action is complete, unless the container process fails, in which case the
handler is aborted.

Faithful to upstream core/v1 Lifecycle.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `postStart` | [`KubernetesCoreV1ApiLifecycleHandler`](dev.planton.kubernetes.KubernetesCoreV1ApiLifecycleHandler.md) |  |  |  |
| `preStop` | [`KubernetesCoreV1ApiLifecycleHandler`](dev.planton.kubernetes.KubernetesCoreV1ApiLifecycleHandler.md) |  |  |  |
| `stopSignal` | `string` |  |  |  |

## Field Details

### postStart

[`KubernetesCoreV1ApiLifecycleHandler`](dev.planton.kubernetes.KubernetesCoreV1ApiLifecycleHandler.md)

`postStart` is called immediately after a container is created. If the
handler fails, the container is terminated and restarted according to its
restart policy. Other management of the container blocks until the hook
completes. More info:
https://kubernetes.io/docs/concepts/containers/container-lifecycle-hooks/#container-hooks

Its fields are described once, on the [KubernetesCoreV1ApiLifecycleHandler](dev.planton.kubernetes.KubernetesCoreV1ApiLifecycleHandler.md) page.

- rule: Set exactly one of exec, httpGet, sleep, tcpSocket

### preStop

[`KubernetesCoreV1ApiLifecycleHandler`](dev.planton.kubernetes.KubernetesCoreV1ApiLifecycleHandler.md)

`preStop` is called immediately before a container is terminated due to an
API request or management event such as liveness/startup probe failure,
preemption, resource contention, etc. The handler is not called if the
container crashes or exits. The Pod's termination grace period countdown
begins before the PreStop hook is executed. Regardless of the outcome of
the handler, the container will eventually terminate within the Pod's
termination grace period (unless delayed by finalizers). Other management
of the container blocks until the hook completes or until the termination
grace period is reached. More info:
https://kubernetes.io/docs/concepts/containers/container-lifecycle-hooks/#container-hooks

Its fields are described once, on the [KubernetesCoreV1ApiLifecycleHandler](dev.planton.kubernetes.KubernetesCoreV1ApiLifecycleHandler.md) page.

- rule: Set exactly one of exec, httpGet, sleep, tcpSocket

### stopSignal

`string` · optional (explicit presence)

`stopSignal` defines which signal will be sent to a container when it is
being stopped. If not specified, the default is defined by the container
runtime in use. StopSignal can only be set for Pods with a non-empty
.spec.os.name.

- rule: {"string":{"in":["SIGABRT","SIGALRM","SIGBUS","SIGCHLD","SIGCLD","SIGCONT","SIGFPE","SIGHUP","SIGILL","SIGINT","SIGIO","SIGIOT","SIGKILL","SIGPIPE","SIGPOLL","SIGPROF","SIGPWR","SIGQUIT","SIGSEGV","SIGSTKFLT","SIGSTOP","SIGSYS","SIGTERM","SIGTRAP","SIGTSTP","SIGTTIN","SIGTTOU","SIGURG","SIGUSR1","SIGUSR2","SIGVTALRM","SIGWINCH","SIGXCPU","SIGXFSZ","SIGRTMIN","SIGRTMIN+1","SIGRTMIN+2","SIGRTMIN+3","SIGRTMIN+4","SIGRTMIN+5","SIGRTMIN+6","SIGRTMIN+7","SIGRTMIN+8","SIGRTMIN+9","SIGRTMIN+10","SIGRTMIN+11","SIGRTMIN+12","SIGRTMIN+13","SIGRTMIN+14","SIGRTMIN+15","SIGRTMAX-14","SIGRTMAX-13","SIGRTMAX-12","SIGRTMAX-11","SIGRTMAX-10","SIGRTMAX-9","SIGRTMAX-8","SIGRTMAX-7","SIGRTMAX-6","SIGRTMAX-5","SIGRTMAX-4","SIGRTMAX-3","SIGRTMAX-2","SIGRTMAX-1","SIGRTMAX"]}}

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
