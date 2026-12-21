# KubernetesPrometheusOperatorApiAttachMetadata

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPrometheusOperatorApiAttachMetadata` -- described once here; every kind that holds it links to this page.

KubernetesPrometheusOperatorApiAttachMetadata attaches metadata of related
objects to discovered targets. Faithful to upstream AttachMetadata. Requires
Prometheus >= 2.37.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `node` | `bool` |  |  |  |

## Field Details

### node

`bool` · optional (explicit presence)

Attach the node's metadata, as `__meta_kubernetes_node_*` labels that
relabelings can copy onto the series (the node's zone or instance type).
Prometheus's service account needs list and watch on Nodes.

## Used By

- KubernetesPodMonitor
- KubernetesServiceMonitor
