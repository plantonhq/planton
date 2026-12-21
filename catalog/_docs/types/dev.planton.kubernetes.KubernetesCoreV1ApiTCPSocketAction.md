# KubernetesCoreV1ApiTCPSocketAction

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiTCPSocketAction` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiTCPSocketAction describes an action based on opening a
socket.

Faithful to upstream core/v1 TCPSocketAction.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `port` | `string` | yes |  |  |
| `host` | `string` |  |  |  |

## Field Details

### port

`string` · required

Number or name of the port to access on the container. Number must be in
the range 1 to 65535. Name must be an IANA_SVC_NAME.

- rule: port is a port number from 1 to 65535, or a port name (up to 15 lowercase letters, digits and hyphens, with at least one letter)
- rule: {"string":{"minLen":"1"}}

### host

`string`

Optional: Host name to connect to, defaults to the pod IP.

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
