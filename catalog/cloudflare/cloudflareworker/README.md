# CloudflareWorker

Deploy a Cloudflare Worker — JavaScript/TypeScript (or Wasm/Python) that runs on
Cloudflare's edge in V8 isolates — along with everything it needs to be useful:
resource bindings, routing, scheduled invocations, and runtime settings.

An apply adopts a Worker that already exists under `workerName` in the
account (one deployed with wrangler, in the dashboard, or by another tool): it
imports it, writes the manifest onto it and deploys the manifest's code as a
new version, deleting nothing. A secret the Worker holds survives when
`inheritBindings` names it.

The kind declares the Worker the way Cloudflare models it: the Worker itself, an
immutable version of its code and bindings, and a deployment that says which
versions serve. An apply uploads a new version only when the code or a version
setting changes, and changes what serves only when `deployment` or the version
does, so a canary, a rollback and an untouched split are all one manifest.

## Versions and deployments

- No `deployment`: the version this apply uploads serves every request.
- A canary: the new version takes a share, the serving one keeps the rest.
- A rollback: an earlier version at 100, with no upload.

```yaml
spec:
  deployment:
    versions:
      - versionId: 91ebe1bd-09dd-4d1d-a855-b2db81a0eb3d   # serving now
        percentage: 90
      - current: true                                    # this apply's version
        percentage: 10
```

A deployment holds one or two versions whose shares add up to 100. A Worker
with Durable Object `migrations` serves one version at a time. `annotations`
names the uploaded version (`workersMessage`, `workersTag`, shown in
Cloudflare's dashboard and wrangler); `deployment.annotations.workersMessage`
names the deployment. `deployment.force` lets a deployment through when
Cloudflare would block it, as when rolling back past a secret change.

Secrets set outside the manifest (`wrangler secret put`, the dashboard) survive
an upload only when `inheritBindings` names them: a versioned upload keeps only
the bindings it names.

## Script source

A Worker carries executable code, static assets, or both. Provide at most one
script source (the two are mutually exclusive), optionally alongside `assets`:

- `content` — inline ES-module source. Best for small or generated scripts and
  for quick iteration.
- `r2Bundle` — `{bucket, path}` pointing at a pre-built bundle stored in an R2
  bucket. Best for CI/CD: build the bundle, upload it to R2, and reference it.
  The Cloudflare connection must carry an R2 key pair that can read the bucket;
  an inline-content Worker needs only the API token.

```yaml
spec:
  accountId: 0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d
  workerName: edge-api
  content: |
    export default { async fetch(req, env) { return new Response("ok"); } }
```

The script is uploaded as the version's main module, `mainModule` (`index.js`
when unset). `contentType` is its type: empty is an ES module,
`application/javascript` a service-worker script, `text/x-python` a Python
Worker.

### Extra modules (`files`)

A script that imports other modules, WebAssembly or data uploads them as
extra modules of the same version. `files` is a map keyed by module name — the
name a module import or a `dataBlobs` / `textBlobs` / `wasmModules` binding's
`part` uses. Each module has a `contentType` and its bytes, either inline as
`contentBase64` or from an R2 object (`r2: {bucket, path}`, read with the same
R2 key pair as `r2Bundle`). The bytes are uploaded exactly as given, so a Wasm
module survives. A module may not take the main module's name, nor
`_headers` / `_redirects` while `assets.config` sets those rules (they are
uploaded as modules of those names).

```yaml
spec:
  content: |
    import addModule from "./add.wasm";
    import { greet } from "./lib.js";
    export default { async fetch() { /* ... */ } };
  files:
    lib.js:
      contentType: application/javascript+module
      contentBase64: ZXhwb3J0IGZ1bmN0aW9uIGdyZWV0KCkge30K
    add.wasm:
      contentType: application/wasm
      r2: { bucket: { value: worker-builds }, path: api/3f2a9c1/add.wasm }
```

## Static assets (static sites & full-stack apps)

Point `assets` at a built site folder to serve it directly from Cloudflare's
edge (Cloudflare Workers Static Assets — the converged successor to Cloudflare
Pages for the build-and-upload model). Use it three ways:

- **Pure static site / SPA** — set `assets` with no script source.
- **Full-stack app** — set `assets` *and* a script source; the script's
  Functions handle dynamic routes while everything else is served as an asset.
- **Programmatic access** — set `assets.bindingName` to expose the asset
  namespace to your script as `env.<NAME>` (e.g. `env.ASSETS.fetch(request)`).

```yaml
spec:
  accountId: 0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d
  workerName: marketing-site
  assets:
    directory: dist            # your build output, uploaded at deploy
    config:
      notFoundHandling: single-page-application   # SPA fallback to /index.html
      htmlHandling: auto-trailing-slash
      headers: |
        /*
          X-Frame-Options: DENY
      redirects: |
        /old /new 301
      # runWorkerFirst: true            # run the script on every request, OR:
      # runWorkerFirstRules: ["/api/*", "!/api/docs/*"]
      # basePath: /docs/                # serve the site under a path prefix
```

`config` is optional. `runWorkerFirst` (all paths) and `runWorkerFirstRules`
(per-path; `!`-prefixed rules take precedence) are mutually exclusive.
`basePath` serves the site under a URL prefix such as `/docs/`; empty means
`/`. A deploy
whose files changed ships a new version of the site, and a deploy whose files
did not change plans no change — the same desired-state flow as any other
Worker change.

### Where the files come from

Set exactly one source:

- `directory` — a folder on the machine that runs the deploy. Use it when you
  deploy from the checkout that built the site.
- `r2` — `{bucket, prefix}` naming a folder in an R2 bucket. Use it when the
  site is built somewhere else, such as a CI job: upload the build output under
  a prefix per build, and point the Worker at it. Planton reads the folder with
  the same R2 key pair as `r2Bundle` (Object Read on the bucket) and places its
  files on the deploy machine before the IaC engine runs, so the engine uploads
  them exactly as it would a local folder. Each object is served at its key
  relative to the prefix (`builds/web/3f2a9c1/assets/app.js` becomes
  `/assets/app.js`). A prefix that holds no objects stops the deploy with an
  error naming the bucket and prefix. `bucket` is a CloudflareR2Bucket
  reference or a literal name.

```yaml
spec:
  accountId: 0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d
  workerName: marketing-site
  r2Bundle:                    # optional: a script built by the same CI job
    bucket: { value: site-builds }
    path: builds/web/3f2a9c1/worker.js
  assets:
    r2:
      bucket: { value: site-builds }
      prefix: builds/web/3f2a9c1/public/
    bindingName: ASSETS
```

## Bindings (grouped by type)

Bindings expose resources to the Worker as JavaScript variables. They are grouped
by type, mirroring `wrangler.toml`, and each cross-resource binding accepts a
literal id or a `valueFrom` reference to the producing resource:

| Group | Binds | Reference kind |
|---|---|---|
| `vars` | plain-text variables (map) | — |
| `secrets` | secret values (managed-secret, JIT-resolved) | — |
| `kvNamespaces` | KV namespaces | CloudflareKvNamespace |
| `r2Buckets` | R2 buckets (+ optional jurisdiction: `eu`, `fedramp`, `fedramp-high`, `us`) | CloudflareR2Bucket |
| `d1Databases` | D1 databases | CloudflareD1Database |
| `hyperdriveConfigs` | Hyperdrive configs | CloudflareHyperdriveConfig |
| `services` | other Workers (service bindings) | CloudflareWorker |
| `queues` | Queue producers (by name) | — |
| `durableObjects` | Durable Object namespaces (optional `scriptName` FK to another Worker) | CloudflareWorker |
| `analyticsEngineDatasets` | Analytics Engine datasets | — |
| `vectorizeIndexes` | Vectorize indexes | — |
| `ai` | Workers AI gateway | — |
| `versionMetadata` | deployed version metadata | — |
| `mtlsCertificates` | mTLS certificates (literal id) | — |
| `dispatchNamespaces` | Workers for Platforms dispatch namespaces (outbound Worker, its `entrypoint`, params) | CloudflareWorker |
| `rateLimits` | Workers rate-limit bindings | — |
| `sendEmail` | Email Routing send_email | — |
| `secretsStoreSecrets` | Secrets Store (literal store + name) | — |
| `secretKeys` | SubtleCrypto keys (material is sensitive) | — |
| `workflows` / `pipelines` | Workflows (literal name, optional `className`, `scriptName` FK) / Pipelines (literal name) | CloudflareWorker |
| `jsonBindings` | JSON config | — |
| `inheritBindings` | bindings kept from an earlier version by name (a secret set outside the manifest) | — |
| `dataBlobs` / `textBlobs` / `wasmModules` | service-worker-syntax parts; each `part` must be a key of `files` | — |
| `browsers` / `images` / `media` | named-only bindings | — |
| `aiSearch` / `aiSearchNamespaces` | AI Search (literal instance / namespace) | — |
| `vpcServices` / `vpcNetworks` | VPC service id, or network id XOR a Zero Trust tunnel (optional Gateway `identity`) | CloudflareZeroTrustTunnel |
| `workerLoaders` | Worker Loader (run other Worker code at runtime; named-only) | — |
| `messaging` | Messaging namespace (literal) | — |
| `artifacts` | Artifacts namespace (literal; need not exist yet) | — |
| `k2` | K2 stream (literal stream id) | — |
| `flagship` | Flagship app for feature flags (literal `appId`) | — |

```yaml
  kvNamespaces:
    - name: CONFIG
      namespaceId:
        valueFrom: { kind: CloudflareKvNamespace, name: app-config, fieldPath: status.outputs.namespace_id }
  d1Databases:
    - name: DB
      databaseId:
        valueFrom: { kind: CloudflareD1Database, name: app-db, fieldPath: status.outputs.database_id }
  secrets:
    - name: API_KEY
      value: <managed-secret-reference>
```

## Routing

- `workersDev` — expose on `<name>.<account-subdomain>.workers.dev`, and serve
  preview URLs with `previewsEnabled`. Written on every apply: leaving it out
  turns workers.dev off. The address is reported as the `workers_dev_url` output.
- `customDomains` — managed hostnames with automatic TLS (Cloudflare infers the
  zone). `enabled` (default true) routes the hostname; `previewsEnabled`
  (default false) serves preview URLs as its subdomains. They cannot both be
  false, and changing either replaces the custom domain.
- `routes` — pattern-based routes within a zone (`{zoneId, pattern}`).

Custom domains, routes and cron triggers are created after the deployment.

## Scheduling and runtime settings

- `schedules` — cron expressions invoking the Worker's scheduled handler.
- `observability` — Workers Logs and traces (`enabled`, `headSamplingRate`, plus nested `logs` / `traces`), Agents observability (`agents`), real-time `issues`, and `redactQueryString`. Each `persist` keeps Cloudflare's default (on) when unset; set it to `false` to stop persisting that data.
- `placement` — where the Worker runs: `mode: smart` (Smart Placement), or `mode: targeted` with one `target` naming the backend it runs near (a cloud `region` such as `aws:us-east-1`, a `hostname`, or a `host:port`).
- `limits` — `cpuMs` and `subrequests` per invocation.
- `logpush`, `tailConsumers` (other Workers that consume this Worker's logs), `tags`.
- `previewsBaseConfig` — the settings new Previews start from: cache, bindings by type, limits, Logpush, observability, placement and tail consumers.
- `migrations` — Durable Object class create/rename/transfer/delete, applied when the version is deployed. Cloudflare treats the tag as a one-shot: a second migration with the same `newTag` is rejected, so this does not belong in an idempotent live scenario.
- `exports` — the declarative alternative to `migrations`: each Worker entrypoint (with a cache override) and Durable Object class (its `storage`, lifecycle `state` and `container`). Mutually exclusive with `migrations`.
- `containers` — containers attached to Durable Object classes this Worker implements.
- `deployment.codeUpdateStrategy` — when the Durable Objects this Worker implements take the deployed code: `mode: immediate`, or `deferred` with an optional `maxDelay` in seconds.
- `force` — let a destroy delete the Worker even while other Workers still reference it (their bindings may break). It is fixed when the apply creates the Worker; a later edit does nothing, and an adopted Worker keeps it unset.
- `cacheOptions`, `packageDependencies` — the global CacheW settings and the npm packages recorded against the build.

`r2Bundle.bucket` is a CloudflareR2Bucket reference (or a literal name).

## Outputs

| Output | Description |
|---|---|
| `script_name` | The Worker's name (the target of a service binding) |
| `account_id` | The account the Worker lives in |
| `worker_id` | The Worker's immutable Cloudflare id (it changes when a Worker is deleted and created again under the same name) |
| `version_id` | The id of the version this apply uploaded (name it in a later `deployment` to keep it serving, or to roll back to it) |
| `version_number` | That version's number, counting up from 1 |
| `deployment_id` | The id of the deployment this apply made |
| `deployment_versions` | That deployment's versions and shares, `current` resolved to `version_id` |
| `custom_domain_hostnames` | Custom-domain hostnames attached to the Worker |
| `route_patterns` | Route patterns mapped to the Worker |
| `custom_domain_ids` | Hostname → Cloudflare domain id (import) |
| `route_ids` | List-index → Cloudflare route id (import) |
| `route_zone_ids` | List-index → zone id (import) |
| `workers_dev_url` | `https://<name>.<account-subdomain>.workers.dev` when `workersDev.enabled`; empty otherwise, or when the account has not claimed its workers.dev subdomain |

## Secrets

`secrets[].value` is secret-by-default: provide a managed-secret reference,
resolved just-in-time at deploy. Plain configuration belongs in `vars`. A
secret set outside the manifest is kept across an upload only when
`inheritBindings` names it.

## Related kinds

- `CloudflareKvNamespace` / `CloudflareWorkersKvPair`, `CloudflareD1Database`,
  `CloudflareR2Bucket`, `CloudflareHyperdriveConfig`, `CloudflareDnsZone`.

## Why this kind wears a drawn bolt

The console shows a Worker with an orange bolt, not the Cloudflare Workers logo, on purpose. Cloudflare's trademark guidelines allow its marks in word form only and reserve its logos for written permission. So under the catalog's logo law ("One Kind, One Glyph" in `architecture/catalog-kind.md`), every Cloudflare kind wears a Planton-drawn glyph, and the `pkg/cataloglogo` gate refuses an `Official` Cloudflare file. The bolt is this kind's glyph in that set. If Cloudflare publishes its icons for third-party use, or grants Planton permission, the official mark replaces it.

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
