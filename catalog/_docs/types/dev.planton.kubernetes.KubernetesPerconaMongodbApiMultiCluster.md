# KubernetesPerconaMongodbApiMultiCluster

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiMultiCluster` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiMultiCluster joins the cluster with members in
other Kubernetes clusters through Multi-Cluster Services. Faithful to
upstream MultiCluster.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `enabled` | `bool` | yes |  |  |
| `DNSSuffix` | `string` |  |  |  |

## Field Details

### enabled

`bool` · required · optional (explicit presence)

Exposes members through Multi-Cluster Services.

- rule: {"required":true}

### DNSSuffix

`string`

The Multi-Cluster Services DNS suffix (`svc.clusterset.local`).

## Used By

- KubernetesMongodb
