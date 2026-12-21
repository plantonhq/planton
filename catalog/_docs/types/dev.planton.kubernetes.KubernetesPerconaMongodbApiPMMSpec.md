# KubernetesPerconaMongodbApiPMMSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiPMMSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiPMMSpec is monitoring through Percona Monitoring
and Management 3: a pmm-client sidecar in every member. PMM 2 is not
supported from operator 1.24.0. Faithful to upstream PMMSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `enabled` | `bool` |  |  |  |
| `serverHost` | `string` |  |  |  |
| `image` | `string` |  | `percona/pmm-client:3.11.0` |  |
| `mongodParams` | `string` |  |  |  |
| `mongosParams` | `string` |  |  |  |
| `containerSecurityContext` | [`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) |  |  |  |
| `resources` | [`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) |  |  |  |
| `customClusterName` | `string` |  |  |  |
| `authenticationMechanism` | `string` |  |  |  |
| `querySource` | `string` |  |  |  |
| `livenessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |
| `readinessProbe` | [`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) |  |  |  |

## Field Details

### enabled

`bool`

Adds the pmm-client sidecar. The PMM server token goes in the system
users Secret under `PMM_SERVER_TOKEN`.

### serverHost

`string`

The PMM server's host.

### image

`string`

The pmm-client image.

- default: `percona/pmm-client:3.11.0`

### mongodParams

`string`

Extra parameters for monitoring mongod.

### mongosParams

`string`

Extra parameters for monitoring mongos.

### containerSecurityContext

[`KubernetesCoreV1ApiSecurityContext`](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md)

The pmm-client container's security context.

Its fields are described once, on the [KubernetesCoreV1ApiSecurityContext](dev.planton.kubernetes.KubernetesCoreV1ApiSecurityContext.md) page.

### resources

[`KubernetesCoreV1ApiResourceRequirements`](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md)

The pmm-client container's resources.

Its fields are described once, on the [KubernetesCoreV1ApiResourceRequirements](dev.planton.kubernetes.KubernetesCoreV1ApiResourceRequirements.md) page.

### customClusterName

`string`

PMM cluster name. If not set Operator uses cr.Name for PMM cluster name.

### authenticationMechanism

`string`

AuthenticationMechanism is the SASL mechanism the PMM client uses to
authenticate the clusterMonitor user against mongod/mongos.

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["SCRAM-SHA-256","SCRAM-SHA-1"]}}

### querySource

`string`

QuerySource defines the source for Query Analytics (QAN) data collection.
Use "profiler" to collect queries via the MongoDB profiler (default),
or "mongolog" to collect queries from mongod log files (requires PMM >=
3.3.0 and mongod configured to write logs to /data/db/logs/).

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["profiler","mongolog"]}}

### livenessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

LivenessProbe overrides the default liveness probe of the pmm-client
container. When not set the Operator uses its built-in liveness probe.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

### readinessProbe

[`KubernetesCoreV1ApiProbe`](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md)

ReadinessProbe sets a readiness probe for the pmm-client container.
When not set the pmm-client container has no readiness probe.

Its fields are described once, on the [KubernetesCoreV1ApiProbe](dev.planton.kubernetes.KubernetesCoreV1ApiProbe.md) page.

- rule: Set at most one of exec, httpGet, tcpSocket, grpc

## Used By

- KubernetesMongodb
