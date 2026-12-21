# KubernetesPerconaMongodbApiLogCollectorSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiLogCollectorSpec` -- described once here; every kind that holds it links to this page.

LogCollectorSpec defines the configuration for enabling and customizing
the log collection component that stores logs in a PVC.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `enabled` | `bool` |  |  |  |
| `image` | `string` |  | `percona/fluentbit:5.2.1-1` |  |
| `resources` | [`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `configuration` | `string` |  |  |  |
| `containerSecurityContext` | [`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) |  |  |  |
| `imagePullPolicy` | `string` |  |  |  |
| `env` | [`[]KubernetesCoreV1ApiEnvVar`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md) |  |  |  |
| `envFrom` | [`[]KubernetesCoreV1ApiEnvFromSource`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvFromSource.md) |  |  |  |
| `logrotate` | [`KubernetesPerconaMongodbApiLogRotateSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiLogRotateSpec.md) |  |  |  |
| `livenessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `readinessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |

## Field Details

### enabled

`bool`

Runs the log collector.

### image

`string`

The Fluent Bit image.

- default: `percona/fluentbit:5.2.1-1`

### resources

[`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

The log collector container's resources.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### configuration

`string`

Fluent Bit configuration, merged into the operator's.

### containerSecurityContext

[`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md)

The log collector container's security context.

Its fields are described once, on the [KubernetesCoreV1ApiSecurityContext](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) page.

### imagePullPolicy

`string`

When the kubelet pulls the image.

### env

[`[]KubernetesCoreV1ApiEnvVar`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md)

Environment variables for the log collector container.

Its fields are described once, on the [[]KubernetesCoreV1ApiEnvVar](dev.planton.kubernetes.KubernetesCoreV1ApiEnvVar.md) page.

### envFrom

[`[]KubernetesCoreV1ApiEnvFromSource`](dev.planton.kubernetes.KubernetesCoreV1ApiEnvFromSource.md)

ConfigMaps or Secrets whose keys become environment variables.

Its fields are described once, on the [[]KubernetesCoreV1ApiEnvFromSource](dev.planton.kubernetes.KubernetesCoreV1ApiEnvFromSource.md) page.

- rule: Set exactly one of configMapRef, secretRef

### logrotate

[`KubernetesPerconaMongodbApiLogRotateSpec`](dev.planton.kubernetes.KubernetesPerconaMongodbApiLogRotateSpec.md)

The logrotate container that rotates the logs.

Its fields are described once, on the [KubernetesPerconaMongodbApiLogRotateSpec](dev.planton.kubernetes.KubernetesPerconaMongodbApiLogRotateSpec.md) page.

### livenessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

LivenessProbe sets a liveness probe for the logs (fluent-bit) container.
When not set the container has no liveness probe.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### readinessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

ReadinessProbe sets a readiness probe for the logs (fluent-bit)
container. When not set the container has no readiness probe.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

## Used By

- KubernetesMongodb
