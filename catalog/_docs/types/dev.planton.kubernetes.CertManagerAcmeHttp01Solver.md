# CertManagerAcmeHttp01Solver

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerAcmeHttp01Solver` -- described once here; every kind that holds it links to this page.

HTTP-01 solver: serve the challenge token over HTTP. Choose how the
ephemeral challenge pods are exposed — through an Ingress or through a
Gateway API HTTPRoute.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `ingress` | [`CertManagerAcmeHttp01IngressSolver`](dev.planton.kubernetes.CertManagerAcmeHttp01IngressSolver.md) |  |  |  |
| `gatewayHttpRoute` | [`CertManagerAcmeHttp01GatewaySolver`](dev.planton.kubernetes.CertManagerAcmeHttp01GatewaySolver.md) |  |  |  |

## Field Details

### ingress

[`CertManagerAcmeHttp01IngressSolver`](dev.planton.kubernetes.CertManagerAcmeHttp01IngressSolver.md)

Route challenge traffic through an Ingress controller.

Its fields are described once, on the [CertManagerAcmeHttp01IngressSolver](dev.planton.kubernetes.CertManagerAcmeHttp01IngressSolver.md) page.

- rule: Set at most one of ingress_class_name (create ephemeral challenge Ingresses with that class) or name (modify an existing Ingress) — they select mutually exclusive strategies

### gatewayHttpRoute

[`CertManagerAcmeHttp01GatewaySolver`](dev.planton.kubernetes.CertManagerAcmeHttp01GatewaySolver.md)

Route challenge traffic through a Gateway API HTTPRoute.

Its fields are described once, on the [CertManagerAcmeHttp01GatewaySolver](dev.planton.kubernetes.CertManagerAcmeHttp01GatewaySolver.md) page.

## Validation Rules

- `http01.exposure_required`: http01 must configure exactly one exposure — 'ingress' (challenge routed through an Ingress controller) or 'gateway_http_route' (challenge routed through a Gateway API gateway)

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
