# KubernetesCoreV1ApiHTTPGetAction

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesCoreV1ApiHTTPGetAction` -- described once here; every kind that holds it links to this page.

KubernetesCoreV1ApiHTTPGetAction describes an action based on HTTP Get
requests.

Faithful to upstream core/v1 HTTPGetAction.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `path` | `string` |  |  |  |
| `port` | `string` | yes |  |  |
| `host` | `string` |  |  |  |
| `scheme` | `string` |  |  |  |
| `httpHeaders` | [`[]KubernetesCoreV1ApiHTTPHeader`](dev.planton.kubernetes.KubernetesCoreV1ApiHTTPHeader.md) |  |  |  |
| `protocol` | `string` |  |  |  |

## Field Details

### path

`string`

`path` to access on the HTTP server.

### port

`string` · required

Name or number of the port to access on the container. Number must be in
the range 1 to 65535. Name must be an IANA_SVC_NAME.

- rule: port is a port number from 1 to 65535, or a port name (up to 15 lowercase letters, digits and hyphens, with at least one letter)
- rule: {"string":{"minLen":"1"}}

### host

`string`

`host` name to connect to, defaults to the pod IP. You probably want to set
"Host" in httpHeaders instead.

### scheme

`string` · optional (explicit presence)

`scheme` to use for connecting to the host. Defaults to HTTP.

- rule: {"string":{"in":["HTTP","HTTPS"]}}

### httpHeaders

[`[]KubernetesCoreV1ApiHTTPHeader`](dev.planton.kubernetes.KubernetesCoreV1ApiHTTPHeader.md)

Custom headers to set in the request. HTTP allows repeated headers.

Its fields are described once, on the [[]KubernetesCoreV1ApiHTTPHeader](dev.planton.kubernetes.KubernetesCoreV1ApiHTTPHeader.md) page.

### protocol

`string` · optional (explicit presence)

`protocol` selects the wire protocol for the probe connection. Nil defaults
to HTTP/1.1.

Requires the H2CContainerProbe feature gate on the cluster; a cluster
without it drops this field from the pod.

- rule: {"string":{"in":["HTTP1","HTTP2"]}}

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
