# CertManagerDns01Webhook

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.CertManagerDns01Webhook` -- described once here; every kind that holds it links to this page.

Webhook DNS-01 — the extension point for every DNS provider without a
built-in solver. A third-party webhook solver (deployed separately, e.g.
cert-manager-webhook-hetzner) receives the challenge and updates DNS.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `groupName` | `string` | yes |  |  |
| `solverName` | `string` | yes |  |  |
| `configYaml` | `string` |  |  |  |

## Field Details

### groupName

`string` · required

API group of the webhook solver (e.g. "acme.hetzner.cloud"), as
documented by the webhook project.

- rule: {"required":true}

### solverName

`string` · required

Solver name within the group (e.g. "hetzner").

- rule: {"required":true}

### configYaml

`string`

Webhook-specific configuration as a YAML document — the schema belongs
to the webhook project (typically credentials secret references and
zone settings). Parsed and passed through as the solver's config.

## Used By

- KubernetesClusterIssuer
- KubernetesIssuer
