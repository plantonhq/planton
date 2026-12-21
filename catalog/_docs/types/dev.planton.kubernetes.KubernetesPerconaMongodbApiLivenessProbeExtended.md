# KubernetesPerconaMongodbApiLivenessProbeExtended

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiLivenessProbeExtended` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiLivenessProbeExtended is a mongod or mongos
liveness probe: Kubernetes' Probe, plus Percona's startup delay. Faithful to
upstream LivenessProbeExtended.

The operator runs its own health check binary as the probe's command; set
the timing fields to tune it, and leave the handler (exec, httpGet,
tcpSocket, grpc) unset unless you replace the check entirely.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `exec` | [`KubernetesCoreV1ApiExecAction`](dev.planton.kubernetes.KubernetesCoreV1ApiExecAction.md) |  |  |  |
| `httpGet` | [`KubernetesCoreV1ApiHTTPGetAction`](dev.planton.kubernetes.KubernetesCoreV1ApiHTTPGetAction.md) |  |  |  |
| `tcpSocket` | [`KubernetesCoreV1ApiTCPSocketAction`](dev.planton.kubernetes.KubernetesCoreV1ApiTCPSocketAction.md) |  |  |  |
| `grpc` | [`KubernetesCoreV1ApiGRPCAction`](dev.planton.kubernetes.KubernetesCoreV1ApiGRPCAction.md) |  |  |  |
| `initialDelaySeconds` | `int32` |  |  |  |
| `timeoutSeconds` | `int32` |  |  |  |
| `periodSeconds` | `int32` |  |  |  |
| `successThreshold` | `int32` |  |  |  |
| `failureThreshold` | `int32` |  |  |  |
| `terminationGracePeriodSeconds` | `int64` |  |  |  |
| `startupDelaySeconds` | `int32` |  |  |  |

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

`tcpSocket` specifies a connection to a TCP port.

Its fields are described once, on the [KubernetesCoreV1ApiTCPSocketAction](dev.planton.kubernetes.KubernetesCoreV1ApiTCPSocketAction.md) page.

### grpc

[`KubernetesCoreV1ApiGRPCAction`](dev.planton.kubernetes.KubernetesCoreV1ApiGRPCAction.md)

`grpc` specifies a GRPC HealthCheckRequest.

Its fields are described once, on the [KubernetesCoreV1ApiGRPCAction](dev.planton.kubernetes.KubernetesCoreV1ApiGRPCAction.md) page.

### initialDelaySeconds

`int32`

Number of seconds after the container has started before liveness probes
are initiated. More info:
https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes

### timeoutSeconds

`int32`

Number of seconds after which the probe times out. Defaults to 1 second.
Minimum value is 1. More info:
https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes

### periodSeconds

`int32`

How often (in seconds) to perform the probe. Default to 10 seconds. Minimum
value is 1.

### successThreshold

`int32`

Minimum consecutive successes for the probe to be considered successful
after having failed. Defaults to 1. Must be 1 for liveness and startup.
Minimum value is 1.

### failureThreshold

`int32`

Minimum consecutive failures for the probe to be considered failed after
having succeeded. Defaults to 3. Minimum value is 1.

### terminationGracePeriodSeconds

`int64` · optional (explicit presence)

Optional duration in seconds the pod needs to terminate gracefully upon
probe failure. The grace period is the duration in seconds after the
processes running in the pod are sent a termination signal and the time
when the processes are forcibly halted with a kill signal. Set this value
longer than the expected cleanup time for your process. If this value is
nil, the pod's terminationGracePeriodSeconds will be used. Otherwise, this
value overrides the value provided by the pod spec. Value must be
non-negative integer. The value zero indicates stop immediately via the
kill signal (no opportunity to shut down). This is a beta field and
requires enabling ProbeTerminationGracePeriod feature gate. Minimum value
is 1. spec.terminationGracePeriodSeconds is used if unset.

### startupDelaySeconds

`int32`

Deprecated upstream: from crVersion 1.23.0 this option has no effect.
Kept so a manifest written for an older crVersion still applies.

## Validation Rules

- `probe.one_source`: Set at most one of exec, httpGet, tcpSocket, grpc

## Used By

- KubernetesMongodb
