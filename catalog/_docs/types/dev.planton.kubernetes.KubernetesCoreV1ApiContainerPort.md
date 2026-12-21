# KubernetesCoreV1ApiContainerPort

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiContainerPort` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiContainerPort represents a network port in a single
container.

Faithful to upstream core/v1 ContainerPort.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` |  |  |  |
| `hostPort` | `int32` |  |  |  |
| `containerPort` | `int32` | yes |  |  |
| `protocol` | `string` |  |  |  |
| `hostIP` | `string` |  |  |  |

## Field Details

### name

`string`

If specified, this must be an IANA_SVC_NAME and unique within the pod. Each
named port in a pod must have a unique name. Name for the port that can be
referred to by services.

### hostPort

`int32`

Number of port to expose on the host. If specified, this must be a valid
port number, 0 < x < 65536. If HostNetwork is specified, this must match
ContainerPort. Most containers do not need this.

### containerPort

`int32` · required · optional (explicit presence)

Number of port to expose on the pod's IP address. This must be a valid port
number, 0 < x < 65536.

- rule: {"required":true}

### protocol

`string` · optional (explicit presence)

`protocol` for port. Must be UDP, TCP, or SCTP. Defaults to "TCP".

Unset, the cluster writes "TCP".

- rule: {"string":{"in":["TCP","UDP","SCTP"]}}

### hostIP

`string`

What host IP to bind the external port to.

## Used By

- KubernetesAgentSandbox
- KubernetesAgentSandboxTemplate
- KubernetesMongodb
