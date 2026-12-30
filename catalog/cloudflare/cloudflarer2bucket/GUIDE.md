# CloudflareR2Bucket guide

Operational judgment for R2 buckets. The README covers what each field is; this covers how the pieces interact.

## Destroy requires an empty bucket

R2 refuses to delete a bucket holding objects, so by default a teardown of a non-empty bucket fails, which protects its data. `forceDestroy: true` makes the destroy empty the bucket first: an R2 job deletes every object permanently, then the bucket goes. The switch lives in IaC state, not at Cloudflare, so it works only when it was applied before the destroy: turn it on, apply, then destroy. Three things still block the delete with it on: event notifications (a bucket that notifies a queue can't be emptied), objects held by lock rules, and in-progress multipart uploads. Without it, empty the bucket yourself (a lifecycle rule with a short expiry, or an explicit purge), and treat "who empties the bucket" as part of every decommission plan.

## Jurisdiction is identity, not configuration

The jurisdiction ("default", "eu", "fedramp", "us") is fixed at creation and joins the import ID as a mandatory third segment — a default-jurisdiction bucket imports with the literal `default`. Every bucket-scoped companion (CORS, lifecycle, lock, notifications, domains) is created inside the same jurisdiction automatically.

## The location hint only counts once

`location` is honored the first time a bucket with that name is created and is best-effort even then. Changing it later changes nothing — the provider deliberately preserves the original placement rather than recreating the bucket.

## r2.dev is for development; custom domains are for production

The managed `r2.dev` public domain (the Public Development URL) is rate-limited and meant for development. Serve production traffic from `custom_domains` on a zone in the same account, which also unlocks Cloudflare's cache and TLS controls.

The module always manages the setting: `publicAccess: true` turns r2.dev on, and false turns it off, so turning public access off in the spec really closes the bucket. An adopted bucket keeps r2.dev only when the spec says true. The provider never reads the setting back, so turning r2.dev on in the dashboard is not seen by a plan, and an apply does not turn it off again on its own. When a bucket is deleted outside the stack and the next apply makes it again, the setting is sent to the new bucket (the bucket's `creation_date` changes, and the r2.dev setting is replaced with it).

## Lock rules guard against mistakes

While a lock rule stands, the objects it matches can't be deleted or overwritten before their window ends, and locked objects keep the bucket non-empty, which blocks destroy. The bucket holds exactly the rules the spec declares: removing a rule, or the whole `lock` block, clears it in Cloudflare, after which the objects it held can be deleted. An adopted bucket keeps its existing rules only when the spec declares them. Anyone who may edit the bucket can remove a rule, so treat lock rules as protection against an accidental delete, not as a compliance hold. Scope them by prefix and keep retention short.

## Event notifications ride the Queues entitlement

Notifications deliver into a Cloudflare Queue, so they inherit the queue's plan gating (see the CloudflareQueue guide) and the queue must exist before the notification that names it.

## Event notifications have their own lifecycle — on both ends

Two live-measured walls (2026-08-26). First, the notification config outlives its bucket: deleting a bucket out-of-band does NOT delete its notification configs, and a dangling config blocks the target queue's deletion with 400 code 11017 "serves as a target for event notifications" — a declared teardown is safe (the notification is destroyed before the bucket), but if a bucket was deleted some other way, delete its notification config explicitly before retiring the queue. Second, the per-queue write MERGES rules instead of replacing them: re-putting a rule identical to one already live answers 400 code 11020 "rules have invalid overlap", so adopting a bucket whose notification config already exists means deleting that config first and letting the next apply re-create it — there is no import and no idempotent re-put.
