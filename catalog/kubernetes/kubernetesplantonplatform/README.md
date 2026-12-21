# Kubernetes Planton Platform

## When NOT to Use This

- **Without the operator** — this kind declares a `PlantonPlatform`
  custom resource; only the Planton operator's CRD admits it and only the
  operator reconciles it. Declare a KubernetesPlantonOperator resource
  first (one operator serves every platform on the cluster).
- **For a guided first install** — the Planton desktop app's self-hosted
  deploy journey walks a cluster from kubeconfig to a signed-in console
  with preflight checks and a managed tunnel. This kind is the
  declarative/GitOps motion, and the day-2 home for any install.
- **For Planton's hosted SaaS** — this deploys YOUR platform on YOUR
  cluster; app.planton.ai needs nothing from you.

## Overview

**KubernetesPlantonPlatform** declares a complete self-hosted Planton
platform — control plane, web console, identity server (Keycloak),
PostgreSQL (CloudNativePG), cache, workflow engine (Temporal), secrets
manager (OpenBAO), and an in-cluster deployment runner — in one
namespace, reconciled by the Planton operator. Several platforms can
share one cluster, each in its own namespace with its own URL, identity,
and databases.

**Zero-config by design:** `version` is the only required choice. A
version-only platform serves console, API, and sign-in on one origin
through a built-in gateway reachable with a single `kubectl
port-forward`, and the first console visitor becomes the admin using a
setup code read from a Secret. The exact commands for both are this
resource's outputs.

**Key design points:**

- **`version` is required, never defaulted** — a default that moved with
  catalog updates would silently upgrade a running platform (databases
  and all) on an ordinary re-apply. Upgrading is a deliberate one-line
  edit.
- **Everything else is opt-in refinement** — a real hostname and TLS
  through the cluster's Ingress controller or its Gateway API Gateway
  (`ingress`), storage classes and sizes (`storage` + per-component
  overrides), database HA (`database.postgresql.replicas: 2` grows a
  streaming-replication pair LIVE), cloud identity for the runner
  (workload-identity annotations or a customer-owned Secret — the
  platform stores no cloud credentials).
- **The spec renders only what you declare** — the operator's own
  defaulting stays authoritative for everything unset, so the manifest
  reads as your decisions and nothing else.
- **Honest shared facts** — one build-events sink per cluster (Tekton
  upstream), so builds feed only ONE build-enabled platform per cluster;
  one operator/CRD schema version per cluster, while each platform pins
  its own `version`.

## Spec Highlights

| Field | Required | Default | Description |
|---|---|---|---|
| `namespace` | yes | — | The platform's namespace (literal or KubernetesNamespace reference) |
| `version` | yes | — | The platform version — THE deliberate choice |
| `ingress` | no | off | Real URL via the cluster's front door — an Ingress controller (`ingress_class_name`) XOR a Gateway API Gateway (`gateway_ref`, whose `name` and `namespace` are KubernetesGateway references: `valueFrom` for a Planton-managed Gateway, `value:` for one created outside Planton); `tls` takes a Secret XOR a cert-manager issuer and requires `hostname` (with `gateway_ref` the listener owns the certificate, so only `issuer` applies); `reachability` (`auto`/`public`/`private`) declares whether the public internet reaches the door — the one fact the operator cannot see from inside the cluster, and what decides the doors that need an inbound path (keyless cloud connections, GitHub webhooks); `auto` reads a hostname over HTTPS as public |
| `gateway.local_port` | no | `8080` | The port-forward door's port — baked into sign-in at first boot |
| `storage` | no | cluster default | Platform-wide class + size; every component can override |
| `database.postgresql.replicas` | no | `1` | 2+ = streaming replication with automatic failover, live |
| `database.postgresql.backup` | no | no backup | Continuous WAL archiving plus scheduled base backups of the platform's own database into an object store you own — `s3`, `gcs`, `azure_blob`, or `r2` (composed by reference from a CloudflareR2Bucket and a bucket-scoped CloudflareAccountApiToken; nothing typed); `retention_policy` (`30d`) and a six-field cron `schedule`; the module materializes the credential Secret before the platform. The `BACKUP` column reads `NotConfigured` without it. The archive carries the bundled secrets manager too (it stores in the same database), so a backup requires the vault's keys to outlive the platform: `vault.auto_unseal` or `vault.init_secret_name` (with the vault off, the platform's secrets key: `control_plane.secrets_key_secret_name`) |
| `database.postgresql.recover_from` | no | — | Restore this platform's database from another platform's archive (the store plus the source's `status.backup.serverName`); honored when the database is first created, and the restored platform archives under a new name |
| `identity.admin_email` | no | setup-code flow | Pre-seed a known admin instead of first-visitor setup |
| `email` | no | no email | Outbound email through your own provider — `smtp` (any relay; `security` `starttls`/`tls`/`none`; a basic-auth Secret, OAuth2, or no credential; an optional private-CA bundle) XOR `resend`; `from.address` is the sending identity both the control plane and the identity server use; credentials are Secret names and references, never values. Absent, invitations are shared as links and the sign-in page has no "Forgot password?" |
| `github` | no | github.com, bring your own App | The GitHub hosts the install works with (`hosts[]`, in the wizard's order: github.com and any GitHub Enterprise Server), the GitHub App registered for the whole install on each (`app.client_id`, and the PEM private key, the webhook secret and a client secret by Secret key reference), and each host's `webhooks` posture (`auto`/`reachable`/`unreachable`). With an App declared every organization connects in one click; its client secret is what lets a team link an installation through the App's sign-in (planton-operator chart 0.30.0+, platform release v0.0.165+), and the App's Callback URL is the console's `/oauth/callbacks/github-install`; a rotated key is live on the next token. `host_login` lets connections use a token in the control plane's own environment, off by default on a shared install |
| `bootstrap` | no | sane seeds | First org/env, extra admins, declared default secret backend (`platform`/`awsSecretsManager`; unset, the vault when it runs, else the platform's own store) |
| `runner`, `build`, `vault` | no | ON | The default-on arms; explicit `enabled: false` is the deliberate opt-out. With the vault off the platform keeps its secrets in its own database under a secrets key the operator mints, and keyless connections go away |
| `control_plane.secrets_key_secret_name` | no | operator-owned Secret | A Secret you own for the platform's secrets key (vault off); the operator mints the key into it and never deletes it; required with the vault off once the database is backed up or restored — keep a copy outside the cluster (planton-operator chart 0.28.0+) |
| `vault.auto_unseal` | no | built-in seal | Seal the vault with a key in your cloud — `aws_kms`, `gcp_kms` (by reference to the catalog's KMS kinds and the seal identity), `azure_key_vault`, or `transit` — so it unseals itself on every start, including after a restore; the key and its grants exist before the platform (the seal is checked at start; GCP needs both KMS roles). Credentials never land in the resource: the module materializes them as a Secret (`<platform>-openbao-seal-creds`) the operator hands to the vault as environment variables |
| `vault.init_secret_name` | no | operator-owned Secret | A Secret you own for the vault's unseal (or recovery) keys and root token; the operator writes it at first boot without an owner reference and never deletes it, reads it on a restore, and it is the vault's break-glass under any seal — keep a copy outside the cluster |
| `vault.service_account_annotations` | no | — | Workload-identity annotations on the vault's ServiceAccount (`<platform>-openbao`) — the keyless seal identity (IRSA, GKE Workload Identity, AKS Workload Identity) |
| `components` | no | off | Opt-in: graph (Neo4j) |
| `control_plane`, `console` | no | — | Replicas, image mirrors, extra env via Secret, the platform's own cloud identity |
| `observability.otlp_http_endpoint` | no | traces off | Where traces go: a trace store's OTLP/HTTP base address, by reference to a KubernetesOtelCollector (or KubernetesTempo, or KubernetesSignoz) `otlp_http_endpoint` output or as a literal; every API request is traced there and the console relays its browser spans to the same store. Metrics need no setting: the control plane and runner always serve them on their Services' port `metrics` (planton-operator chart 0.27.0+) |
| `<component>.resources` | no | the operator's measured size | Kubernetes resources (CPU, memory, `ephemeral-storage`, any other resource name) for any component — `control_plane`, `console`, `runner`, `gateway`, `identity`, `database.postgresql`, `database.redis` (with `max_memory`, its dataset ceiling), `vault`, `components.graph`, `openfga`, and `temporal.{frontend,history,matching,worker}`; each quantity set wins and the rest keep the operator's default (planton-operator chart 0.23.0+) |

## Example

```yaml
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesPlantonPlatform
metadata:
  name: planton
  org: acme-corp
  env: platform
spec:
  namespace:
    value: planton
  create_namespace: true
  version: v0.0.140
```

Apply it, wait for the operator to reach Ready (`kubectl get
plantonplatforms -A` shows phase and URL), then run the
`port_forward_command` output and open `http://localhost:8080`.

## Outputs

| Output | Description |
|---|---|
| `namespace` | The platform's namespace |
| `platform_name` | The CR name — prefix of every operator-created object |
| `gateway_service` | The front-door Service (`{name}-gateway`) |
| `setup_code_secret` | The first-run setup-code Secret |
| `port_forward_command` | The exact command that opens the door |
| `setup_code_command` | The exact command that reads the setup code |

## Destroy

Deleting the resource deletes the platform — databases included. Every
operator-created object is owner-referenced to the declaration and
garbage-collected by Kubernetes, so teardown completes even when the
operator itself is already gone; the database layer removes its volumes
and credentials together. With `database.postgresql.backup` declared, the
archive in the object store survives the teardown, and declaring the
platform again with `database.postgresql.recover_from` brings it back as
itself. Build caches and workflow volumes can survive
in the namespace (its deletion — automatic with `create_namespace: true`
— sweeps them), and the platform's namespace-qualified token-review
ClusterRole/Binding lingers inert until an operator release adds the
janitor.

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
