# KubernetesPerconaMongodbApiLogRotateSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiLogRotateSpec` -- described once here; every kind that holds it links to this page.

LogRotateSpec defines the configuration for the logrotate container.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `configuration` | `string` |  |  |  |
| `extraConfig` | [`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) |  |  |  |
| `schedule` | `string` |  |  |  |
| `livenessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `readinessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |

## Field Details

### configuration

`string`

Configuration allows overriding the default logrotate configuration.

### extraConfig

[`KubernetesCoreV1ApiLocalObjectReference`](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md)

ExtraConfig allows specifying logrotate configuration file in addition to
the main configuration file. This should be a reference to a ConfigMap or
a Secret in the same namespace. Key must contain the .conf extension to
be processed correctly.

NOTE: mongodb.conf is reserved for the default configuration specified by
.configuration field.

Its fields are described once, on the [KubernetesCoreV1ApiLocalObjectReference](dev.planton.kubernetes.KubernetesCoreV1ApiLocalObjectReference.md) page.

### schedule

`string`

Schedule allows specifying the schedule for logrotate.
This should be a valid cron expression.

### livenessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

LivenessProbe sets a liveness probe for the logrotate container.
When not set the container has no liveness probe.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### readinessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

ReadinessProbe sets a readiness probe for the logrotate container.
When not set the container has no readiness probe.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

## Used By

- KubernetesMongodb
