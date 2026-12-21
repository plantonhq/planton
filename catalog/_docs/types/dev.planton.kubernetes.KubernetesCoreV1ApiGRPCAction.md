# KubernetesCoreV1ApiGRPCAction

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiGRPCAction` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiGRPCAction specifies an action involving a GRPC service.

Faithful to upstream core/v1 GRPCAction.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `port` | `int32` | yes |  |  |
| `service` | `string` |  |  |  |
| `mode` | `string` |  |  |  |

## Field Details

### port

`int32` · required · optional (explicit presence)

`port` number of the gRPC service. Number must be in the range 1 to 65535.

- rule: {"required":true}

### service

`string` · optional (explicit presence)

`service` is the name of the service to place in the gRPC
HealthCheckRequest (see
https://github.com/grpc/grpc/blob/master/doc/health-checking.md).

If this is not specified, the default behavior is defined by gRPC.

### mode

`string` · optional (explicit presence)

mode specifies the connection mode for the gRPC health probe. Set to "TLS"
to use TLS without certificate verification. Set to "Plaintext" to use a
plaintext (insecure) connection explicitly. If not specified, the probe
uses a plaintext (insecure) connection.

Requires the GRPCContainerProbeTLS feature gate on the cluster; a cluster
without it drops this field from the pod.

- rule: {"string":{"in":["Plaintext","TLS"]}}

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesMongodb
- KubernetesMongodbClusterSync
- KubernetesStatefulSet
