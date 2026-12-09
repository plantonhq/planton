# CloudflareWorkflow guide

The judgment this guide protects you from: the workflow NAME is the identity, create is an upsert on that name, and the registration is only the binding -- the script, the class, and the running instances each live their own lives.

## Create is a PUT: name collisions adopt, never fail

Cloudflare has no separate create endpoint for workflows -- registration writes to `PUT .../workflows/<name>`. Registering a name that already exists silently adopts and OVERWRITES the existing workflow's binding (class, script, retention, schedules). Two teams using the same workflow name in one account will fight over one registration and neither apply will ever error. Namespace workflow names deliberately (team or system prefixes), exactly as you would Worker script names.

## The registration is not the program

This resource binds a name to a class exported by an ALREADY-DEPLOYED Worker script. Deploy order is script first, workflow second -- the `script_name` reference on a `CloudflareWorker` gives you that ordering for free. The class must subclass `WorkflowEntrypoint` and be exported by name; a typo in `class_name` may register fine and fail only when the first instance runs (verify against your script's exports, not the apply result).

## Retention takes two forms -- pick one and stay with it

`error_retention` / `success_retention` accept integer milliseconds ("86400000") or duration expressions ("1 day"). Cloudflare normalizes internally and the provider suppresses equivalent-value diffs, but mixed forms across manifests make review harder than it needs to be. Choose the duration-expression form for anything a human reads.

## Jurisdiction is chosen once

`jurisdiction` (`eu`, `fedramp`, `us`) decides where the workflow's instances run and store their data. Cloudflare accepts it only when the workflow is created and cannot change it afterwards, so both modules send it at create and ignore any later edit: changing the field in the manifest plans nothing. To move a workflow to another jurisdiction, register a new `workflow_name` with the jurisdiction you need, move your triggers and bindings to it, and destroy the old one once its instances finish.

## Concurrency queues, it does not refuse

`concurrency.limit` caps how many instances run at the same time. Instances created beyond it are not rejected: they queue and start as running instances finish. The limit must stay within the account's own concurrency limit. Cloudflare does not return it on read, so a value changed in the dashboard is not seen as drift, and the next apply sends the manifest's value again.

## Deletion is real -- and the API's answer for a deleted workflow has two documented forms

Live-measured 2026-08-27: a just-deleted workflow answers GET with an honest 404 (error code 10200, "workflow not found"). Cloudflare's own API models a second form -- GET 200 with a non-zero `is_deleted` tombstone marker -- and tooling that probes for existence (including our own E2E verifier) accepts either. If you script against this API, treat "404" and "200 with is_deleted set" as the same fact: the workflow is gone.

## Instances outlive your apply

Destroying the registration does not await or terminate running instances -- they belong to the platform. If a workflow must drain before decommissioning, stop its triggers first (remove `schedules`, stop creating instances from your Worker), let instances finish, then destroy.

## Pairs well with

- [CloudflareWorker](../cloudflareworker/README.md) -- the script that exports the workflow class; its `workflows` bindings reference this registration by name.
- [CloudflareQueue](../cloudflarequeue/README.md) -- queues feed Workers that create workflow instances.
