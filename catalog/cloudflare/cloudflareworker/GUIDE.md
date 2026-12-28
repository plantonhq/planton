# CloudflareWorker guide

A Worker is a script that runs on Cloudflare's edge, plus everything that hangs off it: bindings, routes, schedules, logs, and Durable Object migrations.

## An apply adopts a Worker of the same name

A Worker's name is unique in its account. When the account already holds a Worker named `workerName` (deployed with `wrangler deploy`, in the dashboard, or by another tool), the first apply adopts it on purpose: it imports that Worker, writes the manifest's settings onto it, uploads the manifest's code as a new version and serves it as `deployment` declares. Nothing is deleted. The Worker's earlier versions stay at Cloudflare, and a secret it already holds survives when `inheritBindings` names it. From then on the Worker is Planton's, and the next apply plans no change to it. Each plan reads the account's list of Workers (up to 1000) to find it, with the Workers Scripts Read the connection already needs.

So choose `workerName` deliberately: naming a Worker someone else runs hands it to this manifest.

## The Worker, its versions, and what serves

The kind is three Cloudflare objects, the way Cloudflare models a Worker:

- **The Worker** holds what belongs to it rather than to one release: its name, workers.dev, logs, tags, tail consumers and the settings new Previews start from. Changing these uploads nothing.
- **A version** is an immutable snapshot of the code, bindings, compatibility settings, assets, limits, placement and annotations. An apply that changes any of them uploads a new version; one that changes none uploads nothing. A version is never deleted by Planton, so an earlier one can serve again. Cloudflare keeps the 100 newest versions, older ones for 30 days, and every version a deployment serves.
- **A deployment** says which versions serve and what share of requests each takes. `deployment` declares it. Left out, the version this apply uploads serves every request.

An apply creates a new deployment only when `deployment` changes or a new version is uploaded. So an apply that changes nothing makes no call at all, and a split someone made in the dashboard or with `wrangler versions deploy` keeps serving until the next change. The next change then serves exactly what the manifest declares.

`status.outputs.version_id` is the id of the version the apply uploaded, and `deployment_versions` the versions and shares it declared, with `current` resolved to that id. Which versions serve right now is never an output: read it from Cloudflare.

## A canary, then the rollout

Send the new code a share of requests first. `current` is the version this apply uploads; the other entry is the version serving now, by its id (the `version_id` output of the apply that made it, or a row of `wrangler versions list`):

```yaml
deployment:
  versions:
    - versionId: 91ebe1bd-09dd-4d1d-a855-b2db81a0eb3d   # serving now
      percentage: 90
    - current: true
      percentage: 10
```

Watch errors on the new version, then finish by removing the block (or setting `current` to 100). A deployment holds one or two versions, and the shares add up to 100. Every version in a split must use the same `assets.config.basePath`.

A Worker with `migrations` serves one version at a time: Cloudflare runs one version of each Durable Object, so a split is refused before deploy. Deploy a migrating version at 100.

## Rolling back

A rollback is a deployment of an earlier version, with no upload:

```yaml
deployment:
  versions:
    - versionId: 91ebe1bd-09dd-4d1d-a855-b2db81a0eb3d
      percentage: 100
```

Keep the manifest's code as it is while you roll back: a code change would upload a new version (which serves nothing while no entry is `current`). Cloudflare refuses some rollbacks, as to a version older than a change to a secret; `deployment.force: true` lets the deployment through. `deployment.force` applies to the deployment an apply creates: changing it alone creates nothing.

## Secrets set outside the manifest

A versioned upload keeps only the bindings it names. A secret put with `wrangler secret put` or in the dashboard survives the next upload only when `inheritBindings` names it:

```yaml
inheritBindings:
  - name: STRIPE_KEY
```

Each entry keeps the binding from the latest uploaded version (`versionId` names another one, `oldName` renames it). Planton's Service Hub fills `inheritBindings` with every secret the live Worker holds that the manifest does not set, so a team's `wrangler secret put` keeps working. A hand-written manifest names its own.

## Pick a source

- **Inline `content`** for a small ES module. The minimal and observability E2E scenarios use this. It needs nothing but the Cloudflare API token.
- **`r2Bundle`** for a CI-built artifact. `bucket` is a CloudflareR2Bucket reference (or a literal name); the module fetches the object and uploads it as the version's main module.
- **`assets`** alone for a static site. Combine it with a script for a full-stack app. Its files come from `directory` (a folder on the deploy machine) or `r2` (a folder in an R2 bucket); exactly one is set.

## Assets from R2 are staged before the engine runs

The provider uploads static assets from a local folder: it hashes the folder's files at plan and uploads them at apply. A site built in CI has no folder on the deploy machine, so `assets.r2` names the R2 prefix the build was uploaded to, and Planton downloads every object under it into `.planton-assets` in the engine's working directory before the engine starts. Both modules then hand the provider `./.planton-assets`, so the stored path never changes between runs and only a change in the files plans an assets change.

The staging folder is cleared on every run, so a file the previous build had and this one does not is never uploaded again. A prefix with no objects (a typo, or a build a lifecycle rule expired) stops the deploy with an error naming the bucket and prefix, before the engine runs. A destroy stages nothing. The download uses the same R2 key pair as `r2Bundle`, with list and read access on the assets bucket.

Keep one prefix per build and keep it as long as a redeploy of that build may happen: the folder is read again on every deploy of the Worker, not only the first.

## An R2 bundle needs the connection's R2 keys

Both engines read the bundle through R2's S3-compatible API, and that API is signed with an R2 access key pair, never with the Cloudflare API token. Give the Cloudflare connection an R2 key pair with Object Read on the bundle bucket; Planton hands it to Pulumi through the provider config and to OpenTofu as `TF_VAR_r2_access_key_id` / `TF_VAR_r2_secret_access_key`. Binding a Worker to a bucket (`r2Buckets`) needs no keys at all — only building the script from one does.

The bundle's declared Content-Type does not matter: the modules read the object's raw bytes, so a file uploaded as `application/javascript` deploys exactly as one uploaded as `text/javascript`. An empty object stops the deploy with an error naming it, instead of shipping a Worker with no code.

## Extra modules travel with the script

A version is a set of modules. The script is the main module, named `mainModule` (`index.js` when unset). `contentType` is its type: empty is an ES module, `application/javascript` a service-worker script (the syntax `dataBlobs`, `textBlobs` and `wasmModules` bindings need), `text/x-python` a Python Worker.

`files` uploads further modules beside it: ES modules it imports, Wasm modules, text and binary data. The map key is the module name, which is what an `import "./lib.js"` resolves to and what a `dataBlobs`, `textBlobs` or `wasmModules` binding names in `part` (a binding whose module is not in `files` is refused before deploy). A module cannot take the main module's name, and while `assets.config` sets `headers` or `redirects` it cannot be called `_headers` or `_redirects`: those rules are uploaded as text modules of those names.

Each module's bytes come inline (`contentBase64`) or from an R2 object (`r2`), read with the same R2 key pair and the same raw-bytes rule as `r2Bundle`, and an empty object stops the deploy naming the module. The bytes reach Cloudflare still base64-encoded, never decoded to text, so a Wasm module arrives intact. `contentType` tells Cloudflare what the module is (`application/javascript+module`, `application/wasm`, `text/plain`, `application/octet-stream`). Cloudflare reads each module back with the version; write `contentType` the way Cloudflare reports it to keep the first plan after an import clean.

## Bindings are grouped by type

The provider wants one discriminated `bindings` array. The spec uses the wrangler.toml grain — a typed list per kind — and both engines flatten. Cross-resource bindings take a literal or a `valueFrom` reference.

When Planton has no kind yet (Vectorize, Analytics Engine, Workflows, Pipelines, Secrets Store, mTLS, AI Search, Images, Media, VPC network id, Messaging, Artifacts, K2, Flagship), the id is a literal. When a kind exists, the field is a foreign key: Durable Object and Workflow `scriptName`, tail consumers, R2 bundle bucket, dispatch outbound worker, VPC `tunnelId`.

`tailConsumers` names Workers that consume *this* Worker's logs. Removing the last one leaves the Worker's live list as it is (Cloudflare keeps a list the apply leaves out); clear it in the dashboard.

Any binding, or the code, changing uploads a new version. Every empty list is sent as nothing, never as an empty list: Cloudflare's provider would otherwise see a change on every plan and upload a new version on every apply.

## Migrations are one-shot

`migrations` creates, renames, transfers, or deletes Durable Object classes when the version carrying it is deployed. Cloudflare rejects a second migration with the same `newTag`. Do not put a migration in an idempotent live scenario. Author it, plan it (`e2e/migrations-plan.yaml`), prove it later by hand if needed.

`exports` is the declarative alternative: each Durable Object class and Worker entrypoint the version exports, with a class's `storage` and lifecycle `state` (`renamed` with `renamedTo`, `transferred` with `transferredTo`, `expecting-transfer` with `transferFrom`, `deleted`). Cloudflare takes one or the other on an upload, never both. `containers` attaches a container to a Durable Object class this Worker implements; an export's `container` names it.

## The workers.dev address

`workersDev` is written to the Worker on every apply: leaving it out turns workers.dev off, and a value set in the dashboard is reset to the manifest's. With `workersDev.enabled`, the `workers_dev_url` output carries `https://<name>.<account-subdomain>.workers.dev`, read from the Worker's own record, so a first deploy reports it at apply, never at plan. It stays empty when workers.dev is off, and when the account has never claimed a workers.dev subdomain (a one-time choice in the Cloudflare dashboard). Custom domains, routes and cron triggers are created after the deployment, so none points at a Worker with nothing deployed.

## Observability

`enabled` + `headSamplingRate` set the Worker's switch and default sampling. `enabled` with no `logs` block turns Workers Logs on, invocation logs included: that is what wrangler's `[observability] enabled = true` means, and a Worker whose logs were off gets them on at its next apply. Set `logs.enabled: false` to keep observability on without Workers Logs. Nested `logs` and `traces` add destinations, invocation logs, persist, and (on traces) `propagationPolicy`; `agents` does the same for the Agents SDK (its `headSamplingRate` of 0 inherits the Worker's); `issues.enabled` turns real-time Issues on or off; `redactQueryString` strips query strings from logged and traced URLs.

Each `persist` is sent only when you set it. Unset keeps Cloudflare's default, which is to persist; `false` stops persisting that data (useful when logs or traces only go to `destinations`). `redactQueryString` is always sent with the block, so a value toggled in the dashboard is reset to the manifest's on the next apply.

`propagationPolicy` is feature-gated: on an account without the trace-propagation feature, Cloudflare rejects the whole script upload with 403 code 100342 (measured live). Set it only when the account carries the feature.

## Custom domain toggles replace the domain

A custom domain's `enabled` (route the hostname, default true) and `previewsEnabled` (serve preview URLs as its subdomains, default false) are sent only when set; unset keeps Cloudflare's default, and a value changed in the dashboard is reset to it on the next apply. Both false is refused: a custom domain has to route something. Cloudflare cannot change either value in place, so changing one detaches the hostname and attaches it again; expect a brief gap on that hostname while it reattaches.

## Durable Object code updates

`deployment.codeUpdateStrategy.mode` chooses when the Durable Objects this Worker implements pick up the deployed code: `immediate`, or `deferred` for at most `maxDelay` seconds (0 to 86400, fractions allowed) before the update is forced. Leave the block out to keep Cloudflare's default strategy.

## Deleting a Worker others reference

`force: true` lets a destroy delete the Worker while other Workers still reference it: their service and Durable Object bindings may break, and the Durable Object namespaces this Worker implements are deleted with it. Without it Cloudflare refuses that delete. `force` is fixed when the apply creates the Worker: Cloudflare never stores it, and its provider cannot apply a change to it on its own, so a later edit does nothing. An adopted or imported Worker keeps it unset. To delete a Worker others still reference without it, remove their bindings first. (`deployment.force` is a different setting: it lets a deployment through.)

## Importing an existing Worker

An apply adopts a Worker of its name by itself (above). Importing by hand, the Worker imports by its immutable id (`<account_id>/<worker_id>`), its version by `<account_id>/<worker_id>/<version_id>`, and its deployment by `<account_id>/<name>/<deployment_id>` (the newest deployment is the one serving). Cloudflare never returns a secret's value or a version's assets, so importing a version that carries either plans one new version with the same code on the first apply: it deletes nothing, and the earlier version stays at Cloudflare.

## Trace propagation is an account feature

Traces `propagationPolicy` needs the account's trace-propagation feature: without it Cloudflare rejects the whole script upload with 403 code 100342 (measured live). Leave it unset unless the account carries the feature.
