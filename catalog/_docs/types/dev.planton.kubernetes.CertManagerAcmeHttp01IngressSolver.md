# CertManagerAcmeHttp01IngressSolver

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerAcmeHttp01IngressSolver` -- described once here; every kind that holds it links to this page.

HTTP-01 challenge exposure via Ingress.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `ingressClassName` | `string` |  |  |  |
| `name` | `string` |  |  |  |
| `serviceType` | `string` |  |  |  |

## Field Details

### ingressClassName

`string`

IngressClass used for the ephemeral challenge Ingress (e.g. "nginx").
cert-manager creates new challenge Ingresses with this class. Set either
this or name — not both.

### name

`string`

Name of an EXISTING Ingress to temporarily modify with challenge routes
instead of creating new ones — for controllers (or DNS setups) that
misbehave with ephemeral Ingresses. Set either this or ingress_class_name.

### serviceType

`string` · optional (explicit presence)

Service type for the challenge Service. Defaults to NodePort upstream;
ClusterIP suffices when the Ingress controller routes in-cluster.

- rule: service_type must be NodePort or ClusterIP

## Validation Rules

- `http01.ingress.class_xor_name`: Set at most one of ingress_class_name (create ephemeral challenge Ingresses with that class) or name (modify an existing Ingress) — they select mutually exclusive strategies

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
