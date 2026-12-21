# WorkloadContainerPort

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.WorkloadContainerPort` -- described once here; every kind that holds it links to this page.

**WorkloadContainerPort** is one network port of a container: Kubernetes'
ContainerPort under its own keys, plus the Service-facing mapping
(`service_port`, `app_protocol`) the workload kinds that front pods with a
Kubernetes Service (Deployment and StatefulSet) read.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `containerPort` | `int32` | yes |  |  |
| `protocol` | `string` |  |  |  |
| `hostPort` | `int32` |  |  |  |
| `hostIP` | `string` |  |  |  |
| `appProtocol` | `string` |  |  |  |
| `servicePort` | `int32` |  |  |  |

## Field Details

### name

`string` · required

Port name, e.g. "http", "grpc", "metrics". Must be a lowercase DNS label that
starts and ends alphanumeric. Named ports are referenced by probes and become the
Service port names on service-fronted kinds.

- rule: Port name must contain only lowercase alphanumeric characters and hyphens, and start and end with an alphanumeric character (e.g. "http", "grpc-web")
- rule: {"required":true}

### containerPort

`int32` · required

The port number the container listens on (1–65535).

- rule: {"required":true,"int32":{"lte":65535,"gte":1}}

### protocol

`string` · optional (explicit presence)

`protocol` for port. Must be UDP, TCP, or SCTP. Defaults to "TCP".

Unset, the cluster writes "TCP".

- rule: {"string":{"in":["TCP","UDP","SCTP"]}}

### hostPort

`int32`

Exposes the container port directly on the node's IP (hostPort). Chiefly a
DaemonSet pattern (node-level agents that must be reachable on every node);
on other kinds it constrains scheduling to one pod per node per port — prefer
a Service unless node-local reachability is the point.

- rule: Host port must be between 1 and 65535

### hostIP

`string`

What host IP to bind the external port to.

### appProtocol

`string`

Application protocol hint (e.g. "http", "grpc", "https"). Propagated to the
Service port's appProtocol on service-fronted kinds, where meshes and L7 load
balancers use it to pick the right protocol handling.

### servicePort

`int32`

The port the workload's Kubernetes Service exposes for this container port.
Only meaningful on kinds that create a Service (Deployment, StatefulSet); other
kinds ignore it. E.g. containerPort 8080 with servicePort 80 serves the app on
the conventional port while the process binds an unprivileged one. External
exposure is composed separately with first-class ingress kinds referencing the
workload's exported Service handle — workloads never create ingress themselves.

- rule: Service port must be between 1 and 65535

## Used By

- KubernetesCronJob
- KubernetesDaemonSet
- KubernetesDeployment
- KubernetesFlagd
- KubernetesJob
- KubernetesStatefulSet
