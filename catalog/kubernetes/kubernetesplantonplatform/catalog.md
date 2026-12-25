# Planton Platform

Declares a complete self-hosted Planton platform — control plane, web console, identity server, PostgreSQL, cache, workflow engine, secrets manager, and an in-cluster deployment runner — as a PlantonPlatform custom resource the Planton operator reconciles. Zero-config by design: `version` is the only required choice, the built-in gateway serves console + API + sign-in over a single port-forward, and the first console visitor becomes the admin. Several platforms share one cluster, each in its own namespace with its own URL, identity, and databases — all served by one operator.

## What Gets Created

When you deploy this Infra Component, the IaC module provisions:

- **Kubernetes Namespace** — created only when `createNamespace` is `true`; otherwise the namespace must already exist
- **PlantonPlatform CR** — the one declaration; the OPERATOR then creates the platform from it (workloads, Services, Secrets, volumes — all in the platform's namespace, all named from this resource's name and owner-referenced to the declaration)

## Before You Deploy

### Planton Setup

- **Kubernetes Provider Connection** — an active connection in the Connect module with credentials for the target cluster. Map it as the default for your environment, or specify it explicitly when creating the Infra Component.

### Kubernetes Cluster

- **The Planton operator** — a deployed Planton Operator resource (one per cluster serves every platform). Without it the declaration is never reconciled.
- **A default StorageClass that can actually provision volumes** (or set `storage.storageClassName`) — the operator verifies this before deploying and its status explains any storage problem in plain language.
- **An ingress controller or a Gateway API Gateway** (only for `ingress` — an IngressClass, or a Gateway named by `ingress.gatewayRef`) and **cert-manager** (only for `ingress.tls.issuer`).

## Deploy

### Console

Open the deployment store, find **Planton Platform**, and click **Deploy**. The creation wizard walks you through placement, the version, exposure (port-forward vs ingress/TLS), storage, identity and bootstrap seeding, the runner's cloud identity, and the opt-in components. Start from the **Zero Config** preset in the [Presets](#presets) tab.

### CLI

Create a manifest and apply it:

```yaml
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesPlantonPlatform
metadata:
  name: planton
  org: acme-corp
  env: prod
spec:
  namespace:
    value: planton
  createNamespace: true
  version: v0.0.140
```

```shell
planton apply -f planton.yaml
```

This declares a full zero-config platform: the operator brings up the control plane, console, identity server, databases, secrets manager, and runner in the `planton` namespace. Watch it come up (`kubectl get plantonplatforms -A` — phase, version, URL), then use the `port_forward_command` output to open the door and the `setup_code_command` output for the first-visit setup page. An Infra Job tracks the provisioning in real time.

### InfraChart

When deploying as part of a multi-resource environment, use references to place the platform in a managed namespace:

```yaml
spec:
  namespace:
    valueFrom:
      kind: KubernetesNamespace
      name: planton
      fieldPath: spec.name
  createNamespace: false
  version: v0.0.140
```

The InfraPipeline creates the namespace first, then declares the platform into it. The operator itself is a `depends_on` edge declared through `metadata.relationships` — no spec field consumes an operator output. An Infra Chart that installs Planton carries namespace + operator + platform as one deployable arm.

## Key Configuration

These are the most important decisions when configuring a Planton Platform. Explore the full field reference in the [API Explorer](#api-explorer) tab.

**`version` is required and never defaulted** — a default that moved with catalog updates would silently upgrade a running platform — databases and all — on an ordinary re-apply. Changing this one field IS the upgrade path, and upgrades of a system holding your data must always be a deliberate act.

**Set the URL before the first sign-in** — the identity server bakes the platform URL into its realm at first boot. For port-forward platforms that URL includes `gateway.localPort` (default 8080; two port-forward platforms on one machine need distinct ports); for ingress platforms it is `ingress.hostname`. Deciding exposure after the first visit means re-doing identity setup. `ingress.tls` requires a hostname (a certificate cannot be issued for an auto-derived address) and takes exactly one of `secretName` or a cert-manager `issuer`.

**Pick the front door the cluster already runs** — `ingress` serves the platform through either an Ingress controller (`ingressClassName`, or the cluster's default class) or a Gateway API Gateway (`gatewayRef`: Istio, Envoy Gateway, Cilium, a cloud Gateway); never both. On the Gateway door the operator attaches one route for the hostname and reads the Gateway's listeners — an HTTPS listener that already serves the hostname means `https://` with no `tls` block, and `tls.issuer` has cert-manager issue a certificate for the listener to reference (`tls.secretName` does not apply there). Never route a Gateway of your own to the platform's port-forward Service: pages load, but the platform still advertises `http://localhost:8080` and sign-in goes there. `gatewayRef.name` and `gatewayRef.namespace` are foreign keys to Kubernetes Gateway: when the Gateway is Planton's own, wire both with `valueFrom` in the same Infra Chart and the platform deploys after its Gateway, follows a rename, and shows the edge in the resource graph; a Gateway created outside Planton takes the literal names with `value:`.

**Say whether the internet reaches the door** — `ingress.reachability` is the one fact about the front door the operator cannot observe from inside the cluster, and it decides the doors that need an inbound path from the internet: keyless cloud connections (the cloud fetches the platform's identity documents from the door) and GitHub webhook delivery. `auto` (the default) reads a hostname served over HTTPS as public and anything else as private — the right answer for most installs. Declare `private` when only your network reaches an HTTPS address (split DNS, a corporate CA, an internal load balancer), so those doors stay honestly closed instead of failing at the cloud's first fetch; declare `public` when TLS terminates outside the cluster (an internet-facing ALB with an ACM certificate has no in-cluster `tls` block for `auto` to read). `public` on a disabled ingress is refused — a port-forward door is never reached from the internet.

**Declare email once and both senders use it** — `email` names the one mail provider the control plane (invitations, alerts) and the identity server (password resets) both send through, from `from.address`. Pick one arm: `smtp` for any relay (Exchange Online, Google Workspace, an internal smart host, or a vendor's SMTP endpoint) or `resend` for Resend's API. On a relay, `security` is kept as declared — `starttls` requires the upgrade, `tls` opens TLS from the first byte, `none` is plaintext for credential-free internal relays only — and sign-in is one way: a `kubernetes.io/basic-auth` Secret, an OAuth2 app registration, or no credential. Credentials are Secret names and Secret key references, never values; a rotated Secret is live on the next send. Without `email` the platform is fully usable — invitations are shared as links — and the console's Email settings hand you the exact fragment and Secret command for this install, then prove the relay on demand once it is declared.

**Give the install its own GitHub App** — `github` declares the GitHub hosts your company uses and, on each, a GitHub App registered for the whole install, so every organization connects its repositories in one click instead of registering an App of its own. Register the App on the host it signs for (an App on github.com cannot sign for an enterprise server), set its Callback URL to the console's `/oauth/callbacks/github-install`, keep its private key exactly as GitHub generated it in a Secret in the platform's namespace, and name that key, the App's webhook secret and one of its client secrets by Secret key reference; the control plane reads them as mounted files, so rotating the key is a Secret edit that is live on the next token. The client secret is how a team links an installation: GitHub names the person only through the App's own sign-in, and without it linking is refused (planton-operator chart 0.30.0 or later, platform release v0.0.165 or later). A host whose Secret is missing is reported in the platform's status and offered without an App until it appears. Each host's `webhooks` posture says whether it can reach the install: `auto` follows `ingress.reachability`, `reachable` is for an enterprise server on your private network, and `unreachable` makes Planton check GitHub for pushes instead. Without `github` the install offers github.com and every team brings its own App.

**The runner's cloud identity is yours, never the platform's** — the platform stores no cloud credentials. Give the runner workload-identity annotations (`runner.serviceAccountAnnotations` — IRSA on EKS, Workload Identity on GKE/AKS) or name a customer-owned Secret in `runner.cloudCredentialsSecretName`; rotate by updating YOUR Secret. Disabling the runner leaves a platform that can model infrastructure but not deploy it.

**One build-enabled platform per cluster** — Tekton allows exactly one cluster-wide build-events sink, so builds can feed only one platform per cluster. When several platforms share a cluster, set `build.enabled: false` on all but one.

**Keep builds off the platform's nodes** — a build is the heaviest thing the cluster runs, and a burst of them on the nodes the control plane, console and database share can starve the platform itself. Give builds a node pool of their own, tainted so nothing else lands there and scaling from zero, and name it in `build.scheduling` (a node selector and tolerations). The platform's runner puts both on every build it starts, so every task pod, and the helper pod Tekton uses to keep a run's pods together, lands only on that pool, and each image build step declares what it uses, so the pool adds nodes as builds arrive and queues the rest. Needs operator 0.25.0 or newer. Leave it unset on a single-node cluster.

**Privileged build steps** — build steps run unprivileged: a step asking for anything Kubernetes' baseline Pod Security level forbids (privileged, added capabilities, `hostPath`, `hostPort`, an unmasked `/proc`, a custom SELinux type, or an Unconfined profile on a step that names no non-root user) is refused when its pipeline is compiled. `build.allowPrivilegedSteps: true` allows them on this installation; their memory is then outside the build's size. Needs operator 0.31.0 or newer.

**Largest build size** — `build.largestSize` (`small`, `medium`, `large` or `xlarge`) says the largest build size this installation's build machines hold: no Automatic build grows past it, a build that runs out of memory there says so, and a larger pinned size is refused at once instead of waiting for a machine. Unset, Planton does not know. Needs operator 0.32.0 or newer.

**Opting out of the bundled secrets manager is a whole posture** — with `vault.enabled: false` the platform keeps its secrets in its own database, envelope-encrypted under a secrets key the operator mints into a Secret, and pasted credentials keep working; only keyless connections go away. Before backing up or restoring the database, name a Secret you own for that key in `controlPlane.secretsKeySecretName` and keep a copy outside the cluster. Decide it before installing: switching the vault on a running platform strands the secrets already stored.

**The vault's seal is yours to choose, and its keys are yours to keep** — the bundled secrets manager holds the credentials behind every connection, every managed secret, and the license and OIDC signing keys, and it stores them in the platform's own database. `vault.autoUnseal` seals it with a key in your cloud (AWS KMS, GCP Cloud KMS by reference to the catalog's KMS kinds, Azure Key Vault, or a central OpenBao's transit engine) so it unseals itself on every start; the key and its grants must exist before the platform, because the seal is checked at server start (a GCP identity needs both `cryptoKeyEncrypterDecrypter` and `cloudkms.viewer`). Without a cloud seal the built-in key shares apply, and `vault.initSecretName` names the Secret you own that the operator writes them into at first boot and never deletes — the one object to keep a copy of outside the cluster. Seal credentials never appear in the resource: the module materializes them as a Secret the operator hands to the vault as environment variables.

**Size any component, one quantity at a time** — every component runs the operator's measured default until its `resources` says otherwise: the control plane, console, runner, gateway, identity server, database, store, vault, graph database, OpenFGA, and Temporal's four server services. A quantity you set wins and every other keeps its default, so raising the control plane's memory limit — the one parallel deploys grow, whose heap is 60% of that limit — never means restating its requests. A size the platform cannot run (a request above its limit, Neo4j under its chart's 500m CPU and 2Gi floor, the store's `maxMemory` at or above its memory limit) is refused before anything changes, naming the field and its fix, and `status.components.<component>.sizing` shows every size in effect. Each change rolls that component's pods — a single-instance database restarts. Requires a planton-operator chart 0.23.0 or later.

**Storage is one dial with per-component overrides** — `storage.storageClassName` and `storage.size` govern every platform volume unless a component overrides them; one `size` value lifts every volume above a backend's minimum-size floor. On EKS, `storage.storageClassName: gp3` moves the whole platform off the legacy gp2 class in one line.

**Back up the platform's own database, by reference** — without `database.postgresql.backup` every record the platform keeps lives on one volume in the cluster, and the `BACKUP` column says `NotConfigured`. Declaring it turns on continuous WAL archiving plus a base backup on a schedule (the first one immediately) into an S3, GCS, Azure Blob, or Cloudflare R2 bucket you own, with a retention the store enforces. On R2 the declaration is composed from a `CloudflareR2Bucket` and a `CloudflareAccountApiToken` scoped to it — the arm references the bucket's `accountId` and `jurisdiction` outputs and the token's S3 key pair, and the module materializes the credential as a Secret before the platform so the database is born archiving. `database.postgresql.recoverFrom` declares a new platform restored from such an archive (the same store plus the source's `status.backup.serverName`), honored when its database is first created; the restored platform archives under a new name and never writes over its source. The archive carries the bundled secrets manager too — it stores in the same database — so every connection credential, managed secret, and signing key comes back with the records; what it cannot carry is the keys that open the vault, so a backup requires `vault.autoUnseal` (a cloud key opens the restored vault by itself) or `vault.initSecretName` (a Secret you own holds the keys; keep a copy outside the cluster), and the declaration is refused with neither. `status.backup.vault` states the coverage and names the Secret to keep.

**Watch the platform, by reference** — the control plane and the runner always serve Prometheus metrics, inside the cluster only, on their Services' port named `metrics` (9464; `/actuator/prometheus` on the control plane, `/metrics` on the runner), so one monitor per component — selecting `app.kubernetes.io/managed-by: planton-operator` and its `app.kubernetes.io/name`, which is also the monitor's `jobLabel` — puts the API's outcomes, deployment waits and endings, and the runner's job attempts in your Prometheus. Traces are the one signal with a setting, because they need somewhere to go: `observability.otlpHttpEndpoint` references a `KubernetesOtelCollector` (or a `KubernetesTempo`, or a `KubernetesSignoz`) by its `otlp_http_endpoint` output, and from then on every API request is traced there and the console's browser spans join the same traces. Logs are one JSON object per line on stdout, each carrying its `trace_id`, so a collector reading pod logs links a line to its trace. Requires a planton-operator chart 0.27.0 or later.

**Cluster-shared sub-operators are shared on purpose** — `prerequisites` defaults every sub-operator (CloudNativePG, its Barman Cloud backup plugin, Tekton Pipelines) to `auto`: installed only when absent, respected when something else manages them, and deliberately left behind on destroy because sibling platforms may ride them.

**Destroy takes the databases with it** — deleting the resource tears the whole platform down; every operator-created object is owner-referenced to the declaration, so garbage collection completes the teardown even when the operator is already gone, and the database layer removes its volumes and credentials together. Build caches and workflow volumes can survive in the namespace; when this resource owned the namespace (`createNamespace: true`), its deletion sweeps them.

## Outputs and Dependencies

### What This Kind Consumes

| Dependency | Field | Reference Path |
|------------|-------|-------------------|
| **Kubernetes Namespace** | `namespace` | `spec.name` |
| **Cloudflare R2 Bucket** | `database.postgresql.backup.objectStore.r2.accountId`, `.jurisdiction` (and the same under `recoverFrom`) | `status.outputs.account_id`, `status.outputs.jurisdiction` |
| **Cloudflare Account API Token** | `database.postgresql.backup.objectStore.r2.credentials.accessKeyId`, `.secretAccessKey` (and the same under `recoverFrom`) | `status.outputs.r2_access_key_id`, `status.outputs.r2_secret_access_key` |
| **OpenTelemetry Collector** (or **Grafana Tempo**, **SigNoz**) | `observability.otlpHttpEndpoint` | `status.outputs.otlp_http_endpoint` |

### What This Kind Provides

After provisioning, `status.outputs` contains values that downstream Infra Components can reference (all derive from the declaration itself — the operator's naming is deterministic per platform name, so they are stable from the first apply):

| Output | Description | Common Downstream Use |
|--------|-------------|----------------------|
| `platform_name` | The PlantonPlatform CR name — the prefix of every object the operator creates | kubectl inspection of the platform's workloads |
| `gateway_service` | The built-in front-door gateway Service (`<name>-gateway`) — console, API, and sign-in on one origin | Composing exposure from Ingress or Gateway API kinds |
| `setup_code_secret` | The Secret holding the first-run setup code (`<name>-identity-setup-code`) | Granting bootstrap access to the first-visit setup page |
| `port_forward_command` | The exact command that opens the platform's door on this machine | Workstation access; the Planton desktop app's connect-existing flow |
| `setup_code_command` | The exact command that reads the first-run setup code | First-visit admin setup |

## Common Patterns

Browse the [Presets](#presets) tab for ready-to-deploy configurations.

**Zero config** — a version-only platform behind the built-in gateway: one port-forward opens console, API, and sign-in, and the first visitor becomes the admin. The right start on any cluster, including laptops. Start from the **Zero Config** preset.

**Real hostname with in-cluster TLS** — the platform at your own domain through the cluster's ingress controller, with cert-manager issuing and renewing the certificate. Set the hostname before the first sign-in. Start from the **Ingress + TLS** preset.

**Real hostname through a Gateway API Gateway** — the platform behind the Gateway the cluster already runs (Istio, Envoy Gateway, Cilium, a cloud Gateway); the Gateway's HTTPS listener serves the hostname, so no in-cluster `tls` block is needed. Start from the **Gateway API Front Door** preset.

**EKS-shaped platform** — gp3 storage for every volume, the AWS Load Balancer Controller serving the hostname with an ACM certificate at the edge (no in-cluster `tls` block), and IRSA giving the runner keyless AWS identity. Start from the **EKS** preset.

**A platform that survives its cluster** — the platform's own database archiving continuously to a Cloudflare R2 bucket declared beside it, the credential a reference to the token resource that minted it, and the same declaration plus `recoverFrom` bringing the platform back as itself. Start from the **Backups to Cloudflare R2** preset.

**A platform you can watch** — the platform's traces sent to the cluster's trace collector by reference, and a monitor reading the metrics both components always serve, so the API's outcomes, a slow deployment's wait, and the failing call's trace are in the same Grafana as everything else the cluster runs. Start from the **Observability** preset.

## Works With

- [**Planton Operator**](/infra/catalog/kubernetes/planton-operator) — the hard prerequisite: the manager that reconciles this declaration; one per cluster serves every platform
- [**Kubernetes Namespace**](/infra/catalog/kubernetes/namespace) — provides the platform's namespace when composed in an InfraChart
- [**Cert Manager**](/infra/catalog/kubernetes/cert-manager) — issues and renews the ingress certificate when `ingress.tls.issuer` is used, and secures the operator's link to the database backup plugin when a backup is declared
- [**Cloudflare R2 Bucket**](/infra/catalog/cloudflare/r2-bucket) — the archive the platform's database backs up to on the `r2` arm; its `account_id` and `jurisdiction` outputs are referenced, never typed
- [**Cloudflare Account API Token**](/infra/catalog/cloudflare/account-api-token) — the bucket-scoped credential for that archive, exported as the S3 key pair the `r2` arm references
- [**OpenTelemetry Collector**](/infra/catalog/kubernetes/otel-collector) — the trace store the platform's traces go to; its `otlp_http_endpoint` output is referenced, never typed (Tempo and SigNoz export the same output)
- [**Kubernetes Service Monitor**](/infra/catalog/kubernetes/service-monitor) — reads the metrics the control plane and the runner always serve on their `metrics` port
