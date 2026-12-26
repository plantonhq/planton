# CloudflareWorker Terraform module

Provisions a Cloudflare Worker as Cloudflare models it (the Worker, a version of its code, and the deployment that serves it) and the companions that hang off it: custom domains, routes, and cron triggers.

## What this module creates

- `data.cloudflare_workers` and an `import` block — the account's Workers, read on every plan; a Worker already named `worker_name` that is not yet in the state is imported as `cloudflare_worker.main` (`<account_id>/<worker_id>`), so the apply adopts it instead of failing with 409. OpenTofu skips the import once the Worker is in the state
- `cloudflare_worker` — the Worker's own settings: name, workers.dev (`subdomain`, written on every apply), observability, logpush, tags, tail consumers, previews base config, and the delete's `force` (fixed at create: `ignore_changes`, because the provider fails a force-only update)
- `cloudflare_worker_version` — the immutable version: modules (the script as the main module, `files`, and the assets' `_headers`/`_redirects` rules), bindings (flattened from typed lists), assets, compatibility, migrations or exports, containers, placement, limits, annotations. Any change replaces it, which uploads a new version; the provider never deletes one. `deploy` is never set, and every empty list is sent as null
- `cloudflare_workers_deployment` — the versions that serve and their shares, from `deployment` (the uploaded version at 100 when unset). Every argument replaces it; later changes to `force` are ignored
- `cloudflare_workers_custom_domain` — one per hostname (`environment` is deprecated and omitted), after the deployment
- `cloudflare_workers_route` — one per pattern, after the deployment
- `cloudflare_workers_cron_trigger` — when `schedules` is set, after the deployment
- `data.aws_s3_object` — `bundle` when `r2_bundle` is set, and `files` once per module of `files` that comes from R2 (R2 is S3-compatible); each reads the object's bytes whatever its Content-Type and refuses an empty object. The bytes reach the version still base64-encoded, never decoded to text

When `assets.r2` is set, `assets.directory` on the version is `./.planton-assets`: Planton downloads the R2 folder into that folder of the module directory (the engine's working directory) before the engine runs. Running the module directly, place the site's files there yourself.

`variables.tf` mirrors the spec field for field (proto names, snake_case); keep it in step with `v1alpha1/spec.proto`.

## Credentials

- **Cloudflare API token** — `CLOUDFLARE_API_TOKEN` (or `CLOUDFLARE_API_KEY` + `CLOUDFLARE_EMAIL`), read by the empty `cloudflare` provider block. This is all an inline-content Worker needs.
- **R2 key pair** — only for `r2_bundle` and the R2 modules of `files`. `credentials.tf` declares `r2_access_key_id`, `r2_secret_access_key`, and `r2_endpoint`; Planton fills them from the Cloudflare connection's R2 keys as `TF_VAR_r2_*`. Running the module directly, set those variables yourself (a null key falls back to the storage provider's own `AWS_*` chain). The pair needs Object Read on the bundle and file buckets.

Without an R2 read the `aws.r2` provider is configured with a placeholder key pair and every skip flag, so it makes no network call and no request is ever signed with it (`provider.tf` explains why the block exists at all).

The committed `.terraform.lock.hcl` fixes both providers, the Cloudflare one and the AWS one behind the `aws.r2` alias, to the catalog's locked releases; `tofu init -lockfile=readonly` installs exactly those.

## Outputs

`script_name`, `account_id`, `worker_id`, `version_id`, `version_number`, `deployment_id`, `deployment_versions` (`current` resolved to the uploaded version), `custom_domain_hostnames`, `route_patterns`, `workers_dev_url` (empty when workers.dev is off), plus keyed maps `custom_domain_ids` (by hostname), `route_ids` and `route_zone_ids` (by list index) so import can reassemble `{account_id}/{domain_id}` and `{zone_id}/{route_id}`.

## Feature-gated fields

Traces `propagation_policy` needs the account's trace-propagation feature: without it Cloudflare rejects the Worker with 403 code 100342 (measured live). Leave it unset unless the account carries the feature.

## Usage

```bash
planton apply -f manifest.yaml --iac terraform
```
