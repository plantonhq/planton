# CertManagerAcmeSolver

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerAcmeSolver` -- described once here; every kind that holds it links to this page.

One ACME challenge solver: HOW to prove control of requested names.
Exactly one of http01 / dns01 per solver. cert-manager picks the solver
whose selector most specifically matches the certificate's names; a solver
with no selector is the catch-all.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `selector` | [`CertManagerAcmeSolverSelector`](dev.planton.kubernetes.CertManagerAcmeSolverSelector.md) |  |  |  |
| `http01` | [`CertManagerAcmeHttp01Solver`](dev.planton.kubernetes.CertManagerAcmeHttp01Solver.md) |  |  |  |
| `dns01` | [`CertManagerAcmeDns01Solver`](dev.planton.kubernetes.CertManagerAcmeDns01Solver.md) |  |  |  |

## Field Details

### selector

[`CertManagerAcmeSolverSelector`](dev.planton.kubernetes.CertManagerAcmeSolverSelector.md)

Restricts which certificates this solver applies to. Empty selector =
catch-all. When multiple solvers match, the most specific selector wins
(dns_names beats dns_zones beats match_labels beats catch-all).

Its fields are described once, on the [CertManagerAcmeSolverSelector](dev.planton.kubernetes.CertManagerAcmeSolverSelector.md) page.

### http01

[`CertManagerAcmeHttp01Solver`](dev.planton.kubernetes.CertManagerAcmeHttp01Solver.md)

HTTP-01: cert-manager provisions an ephemeral challenge endpoint that
the CA fetches over HTTP on port 80. Cannot issue wildcards.

Its fields are described once, on the [CertManagerAcmeHttp01Solver](dev.planton.kubernetes.CertManagerAcmeHttp01Solver.md) page.

- rule: http01 must configure exactly one exposure — 'ingress' (challenge routed through an Ingress controller) or 'gateway_http_route' (challenge routed through a Gateway API gateway)

### dns01

[`CertManagerAcmeDns01Solver`](dev.planton.kubernetes.CertManagerAcmeDns01Solver.md)

DNS-01: cert-manager publishes a TXT record through the configured DNS
provider. The only challenge type that can issue wildcard certificates,
and the one that works for cluster-internal or non-public services.

Its fields are described once, on the [CertManagerAcmeDns01Solver](dev.planton.kubernetes.CertManagerAcmeDns01Solver.md) page.

- rule: dns01 must configure exactly one DNS provider (cloudflare, route53, azure_dns, gcp_cloud_dns, digitalocean, rfc2136, acme_dns, akamai, or webhook for third-party solvers)

## Validation Rules

- `solver.challenge_required`: Each solver must configure exactly one challenge type — 'http01' (proves control of a domain by serving a token over HTTP; requires public reachability on port 80) or 'dns01' (proves control by publishing a DNS TXT record; required for wildcard certificates)

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
