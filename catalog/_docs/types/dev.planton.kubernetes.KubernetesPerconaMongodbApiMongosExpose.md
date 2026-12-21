# KubernetesPerconaMongodbApiMongosExpose

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiMongosExpose` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiMongosExpose is how mongos is exposed. Faithful
to upstream MongosExpose.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `servicePerPod` | `bool` |  |  |  |
| `nodePort` | `int32` |  |  |  |
| `type` | `string` |  |  |  |
| `exposeType` | `string` |  |  |  |
| `loadBalancerSourceRanges` | `[]string` |  |  |  |
| `loadBalancerClass` | `string` |  |  |  |
| `annotations` | `map<string, string>` |  |  |  |
| `serviceAnnotations` | `map<string, string>` |  |  |  |
| `labels` | `map<string, string>` |  |  |  |
| `serviceLabels` | `map<string, string>` |  |  |  |
| `internalTrafficPolicy` | `string` |  |  |  |
| `externalTrafficPolicy` | `string` |  |  |  |
| `externalDNS` | [`KubernetesPerconaMongodbApiExternalDNSConfig`](dev.planton.kubernetes.KubernetesPerconaMongodbApiExternalDNSConfig.md) |  |  |  |

## Field Details

### servicePerPod

`bool`

One Service per router instead of one for all.

### nodePort

`int32`

The node port, for type NodePort.

### type

`string`

The Service type: `ClusterIP`, `NodePort` or `LoadBalancer`.

### exposeType

`string`

Deprecated upstream: use `type`.

### loadBalancerSourceRanges

`[]string`

CIDR ranges allowed through a load balancer.

### loadBalancerClass

`string` · optional (explicit presence)

The load balancer implementation; set only at creation.

### annotations

`map<string, string>`

Annotations on the Service.

### serviceAnnotations

`map<string, string>`

Deprecated upstream: use `annotations`.

### labels

`map<string, string>`

Labels on the Service.

### serviceLabels

`map<string, string>`

Deprecated upstream: use `labels`.

### internalTrafficPolicy

`string` · optional (explicit presence)

`Cluster` or `Local`.

### externalTrafficPolicy

`string`

`Cluster` or `Local`.

### externalDNS

[`KubernetesPerconaMongodbApiExternalDNSConfig`](dev.planton.kubernetes.KubernetesPerconaMongodbApiExternalDNSConfig.md)

Records external-dns creates for the Service.

Its fields are described once, on the [KubernetesPerconaMongodbApiExternalDNSConfig](dev.planton.kubernetes.KubernetesPerconaMongodbApiExternalDNSConfig.md) page.

## Used By

- KubernetesMongodb
