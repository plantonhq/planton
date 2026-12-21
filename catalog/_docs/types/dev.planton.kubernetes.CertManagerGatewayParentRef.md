# CertManagerGatewayParentRef

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerGatewayParentRef` -- described once here; every kind that holds it links to this page.

Reference to a parent Gateway for challenge HTTPRoutes — the Gateway API
ParentReference shape, curated to the fields that select a Gateway.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `name` | `string` | yes |  |  |
| `namespace` | `string` |  |  |  |
| `sectionName` | `string` |  |  |  |

## Field Details

### name

`string` · required

Gateway name.

- rule: {"required":true}

### namespace

`string`

Gateway namespace. Empty = same namespace as the challenge route.

### sectionName

`string`

Specific listener section name on the Gateway (empty = all listeners).

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
