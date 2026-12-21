# KubernetesPerconaMongodbApiExposeTogglable

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiExposeTogglable` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiExposeTogglable exposes each replica set member
with its own Service. Faithful to upstream ExposeTogglable.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `enabled` | `bool` | yes |  |  |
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

### enabled

`bool` · required · optional (explicit presence)

Creates a Service per member.

- rule: {"required":true}

### type

`string`

The Services' type: `ClusterIP`, `NodePort` or `LoadBalancer`.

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

Annotations on the Services (a cloud's load balancer settings).

### serviceAnnotations

`map<string, string>`

Deprecated upstream: use `annotations`.

### labels

`map<string, string>`

Labels on the Services.

### serviceLabels

`map<string, string>`

Deprecated upstream: use `labels`.

### internalTrafficPolicy

`string` · optional (explicit presence)

`Cluster` or `Local`.

### externalTrafficPolicy

`string`

`Cluster` or `Local` (keeps the client's address).

### externalDNS

[`KubernetesPerconaMongodbApiExternalDNSConfig`](dev.planton.kubernetes.KubernetesPerconaMongodbApiExternalDNSConfig.md)

Records external-dns creates for the Services.

Its fields are described once, on the [KubernetesPerconaMongodbApiExternalDNSConfig](dev.planton.kubernetes.KubernetesPerconaMongodbApiExternalDNSConfig.md) page.

## Used By

- KubernetesMongodb
