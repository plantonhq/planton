# The Parity Check Measures Every Setting at Any Depth

## Why

The Terraform parity page said every configurable argument of the pinned provider is representable through a kind, but for Cloudflare and Stripe the check behind it read only each resource's top-level arguments. Both providers declare structured settings as plugin-framework nested attributes, and the distiller dropped them, so a setting such as an identity provider's `config.force_authn` was never measured. AWS's attributes typed as a list or set of objects, presence-only blocks on every provider, and empty spec messages were blind spots of the same kind. A coding agent trusting the page had no way to tell a modeled nested setting from a missing one.

## What changed in the check

- **The distiller keeps nested attributes** (`nested_type`, with their nesting mode), and the schema model walks them leaf by leaf, exactly like nested blocks. The Cloudflare and Stripe schema artifacts are regenerated; the others are byte-identical.
- **Object-typed attributes** (`object`, and a list, set or map of objects) expand into their fields when the schema is read. A field inherits its parent's configurability; the object's optional-attribute list decides which fields are optional.
- **A presence flag is one setting on both sides**: a nested block with nothing configurable inside (`pubsub_wrapper {}`) in the provider census, and a message with no fields (an Access rule's `everyone: {}`) in the spec census.
- **Two new stale rules**: a mapping that governs no argument (longer mappings or exclusions take everything under it), and a `specExclusions` entry on a field a provider argument reaches. Both are findings, because each would tell the next reader something false.
- **A guard** in the committed-artifact test fails any configurable attribute that carries neither a type nor nested attributes, so the blind spot cannot return with a future distiller change.

## What changed in the manifests

Every enrolled kind whose provider declares structured settings now names its nested paths exactly: 46 Cloudflare kinds, 7 Stripe kinds, 36 AWS kinds and 18 Google Cloud kinds. Mappings that funneled many settings through a parent are replaced by subtree mappings where the proto mirrors the provider, with an exact mapping for each renamed child. Judgments that lived only in comments are checked entries now (an Access application's inline policies, a device profile's Global Acceleration, a list's items). Dead block-level mappings and false spec exclusions are gone.

## What changed in the kinds

The deeper measurement found settings no kind modeled. Four are modeled now:

- **CloudflareRuleset**: `origin_range_requests.mode` (`on`, `off`, `default`) on `set_cache_settings` rules.
- **CloudflareZeroTrustAccessGroup** and **CloudflareZeroTrustAccessPolicy**: `device_posture.account_id`, the account that owns the posture integration, in include, exclude and require.
- **CloudflareZeroTrustAccessApplication**: the `target_criteria` rule format, `include`, `require` and `exclude`, each with `tags` and a `target_attributes.hostname` selector, beside the legacy `target_attributes` map.
- **GcpArtifactRegistryRepo**: `remote_repository_config.no_cache`, a Docker connector repository that proxies without caching and needs upstream credentials.

Each is in the spec, both modules and the docs, with CEL rules and spec tests. All are additions; no field is removed or renumbered.

One is excluded with its reason: **CloudflareQueue**'s `settings.email`, `settings.pagerduty` and `settings.webhooks` belong to a `notification` consumer type that the provider's schema carries but Cloudflare's Queues API refuses (400 code 10026 even for a bare `{"type":"notification"}`), so a field for them could never apply.

## The public pages

Cloudflare reads 66 of 66 kinds at total accounting with every nested setting counted. AWS (179 of 202), Google Cloud (169 of 186), DigitalOcean (29 of 31) and Stripe (16 of 16) hold their counts under the deeper measurement.
