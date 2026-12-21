# KubernetesGatewayApiFraction

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesGatewayApiFraction` -- described once here; every kind that holds it links to this page.

KubernetesGatewayApiFraction represents a fraction used for traffic
splitting (e.g., mirror percentages).

Upstream: Fraction in apis/v1/shared_types.go

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `numerator` | `int32` | yes |  |  |
| `denominator` | `int32` |  |  |  |

## Field Details

### numerator

`int32` · required · optional (explicit presence)

Numerator of the fraction. Must be non-negative. Required: the Gateway
API refuses a fraction without it, and 0 (mirror nothing) is a valid
value, so the field carries presence.

- rule: {"required":true,"int32":{"gte":0}}

### denominator

`int32` · optional (explicit presence)

Denominator of the fraction.

Upstream default: 100

- rule: {"int32":{"gte":1}}

## Validation Rules

- `fraction.numerator_lte_denominator`: numerator must be less than or equal to denominator

## Used By

- KubernetesGrpcRoute
- KubernetesHttpRoute
