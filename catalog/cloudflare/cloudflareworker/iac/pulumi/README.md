# CloudflareWorker Pulumi module

Provisions a Cloudflare Worker script and the companions that hang off it: workers.dev subdomain, custom domains, routes, and cron triggers.

## What this module creates

- `cloudflare.WorkersScript` — script, bindings (flattened from typed lists), assets, migrations, observability, placement, limits
- `cloudflare.WorkersScriptSubdomain` — when `workersDev.enabled`
- `cloudflare.WorkersCustomDomain` — one per hostname (`environment` is deprecated and omitted)
- `cloudflare.WorkersRoute` — one per pattern
- `cloudflare.WorkersCronTrigger` — when `schedules` is set
- R2 fetch via the AWS S3 provider — only when `r2Bundle` is set or a part of `files` comes from R2. The provider signs with the connection's R2 key pair (`provider_config.r2`, falling back to the ambient `AWS_*` chain when absent) and reads each object's raw bytes whatever its Content-Type; an empty object stops the program with an error naming it. A file part's bytes reach the script still base64-encoded, never decoded to text
- `cloudflare.getWorker` read — only when `workersDev.enabled`; the Worker's own record carries its workers.dev address, read after the script and its subdomain exist

When `assets.r2` is set, `assets.directory` on the script is `./.planton-assets`, relative to the program's working directory: Planton downloads the R2 folder there before the engine runs (`pkg/iac/stagedassets`).

## Outputs

`script_id`, `script_name`, `custom_domain_hostnames`, `route_patterns`, `workers_dev_url` (empty when workers.dev is off), plus keyed maps `custom_domain_ids` (by hostname), `route_ids` and `route_zone_ids` (by list index) so import can reassemble `{account_id}/{domain_id}` and `{zone_id}/{route_id}`.

## Feature-gated fields

Traces `propagationPolicy` needs the account's trace-propagation feature: without it Cloudflare rejects the whole script upload with 403 code 100342 (measured live). Leave it unset unless the account carries the feature.

## Usage

```bash
planton apply -f manifest.yaml --iac pulumi
```
