# CloudflareWorker Pulumi module

Provisions a Cloudflare Worker as Cloudflare models it (the Worker, a version of its code, and the deployment that serves it) and the companions that hang off it: custom domains, routes, and cron triggers.

## What this module creates

Each resource comes from `pkg/cloudflare/cloudflaresdk/<resource>`, the per-resource split of the provider's SDK.

- `cloudflare.getWorkers` read and a `pulumi:index:Stash` — the account's Workers, read on every update; a Worker already named `workerName` on the stack's first update is adopted through the Worker's `Import` option (`<account_id>/<worker_id>`). The stash keeps that first answer, so a Worker the program created is never imported, and an adoption whose update failed later is recognised as done
- `cloudflare.Worker` — the Worker's own settings: name, workers.dev (`subdomain`, written on every update, whose `url` is the `workers_dev_url` output), observability, logpush, tags, tail consumers, previews base config, and the delete's `force` (fixed at create: `IgnoreChanges`, because the provider fails a force-only update)
- `cloudflare.WorkerVersion` — the immutable version: modules (the script as the main module, `files`, and the assets' `_headers`/`_redirects` rules), bindings (flattened from typed lists), assets, compatibility, migrations or exports, containers, placement, limits, annotations. Any change replaces it, which uploads a new version; `deploy` is never set, and every empty list is left unset
- `cloudflare.WorkersDeployment` — the versions that serve and their shares, from `deployment` (the uploaded version at 100 when unset); `IgnoreChanges` on `force`
- `cloudflare.WorkersCustomDomain` — one per hostname (`environment` is deprecated and omitted), after the deployment
- `cloudflare.WorkersRoute` — one per pattern, after the deployment
- `cloudflare.WorkersCronTrigger` — when `schedules` is set, after the deployment
- R2 fetch via the AWS S3 provider — only when `r2Bundle` is set or a module of `files` comes from R2. The provider signs with the connection's R2 key pair (`provider_config.r2`, falling back to the ambient `AWS_*` chain when absent) and reads each object's raw bytes whatever its Content-Type; an empty object stops the program with an error naming it. The bytes reach the version still base64-encoded, never decoded to text

When `assets.r2` is set, `assets.directory` on the version is `./.planton-assets`, relative to the program's working directory: Planton downloads the R2 folder there before the engine runs (`pkg/iac/stagedassets`).

## Outputs

`script_name`, `account_id`, `worker_id`, `version_id`, `version_number`, `deployment_id`, `deployment_versions` (`current` resolved to the uploaded version), `custom_domain_hostnames`, `route_patterns`, `workers_dev_url` (empty when workers.dev is off), plus keyed maps `custom_domain_ids` (by hostname), `route_ids` and `route_zone_ids` (by list index) so import can reassemble `{account_id}/{domain_id}` and `{zone_id}/{route_id}`.

## Feature-gated fields

Traces `propagationPolicy` needs the account's trace-propagation feature: without it Cloudflare rejects the Worker with 403 code 100342 (measured live). Leave it unset unless the account carries the feature.

## Usage

```bash
planton apply -f manifest.yaml --iac pulumi
```
