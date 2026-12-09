# CloudflareBotManagement guide

The judgment this guide protects you from: Bot Management has no delete at Cloudflare, so this resource's destroy restores nothing -- and every field you set becomes a value you own until you explicitly set it to something else. Read the destroy section before you deploy, not after.

## Destroy is a no-op: revert before you retire

Cloudflare's Bot Management API has no delete operation. Destroy drops the resource from state and walks away; the live configuration keeps serving. Cloudflare's own tooling warns the same.

The consequence: if you set `fight_mode: true` and later delete the resource, Fight Mode stays on indefinitely, with nothing in your infrastructure declaring it. The discipline is revert-before-retire: before removing a field or destroying the resource, set every managed field to the value the zone should keep, apply, and only then remove it.

## Unset means unmanaged, with two exceptions

The module never sends defaults of its own. Every settings field is presence-tracked, and only fields you set produce an API write. If the module sent "sensible defaults" for the other fields when you managed one, it would take ownership of values it can never give back, and the first apply would silently overwrite whatever the dashboard or a plan default had put there.

Two fields are the exception, because Cloudflare's provider gives them a default of false and sends it whenever they are left out: `is_robots_txt_managed` and `ai_bots_migration_opt_out`. Both are always sent. A managed robots.txt turned on in the dashboard is turned off on the next apply, and an AI-bot migration opt-out is cleared, unless the manifest declares `true`. When you adopt a zone, read both from the dashboard first and declare what it has.

Validation enforces the same philosophy at the floor: a spec with only `zone_id` is rejected, because a resource that manages nothing would deploy nothing.

## Plan families are Cloudflare's wall

Fields group into four families. Setting a field the zone's plan does not include fails at the API, not here -- the plan walls move, and they are Cloudflare's.

- **Free:** `fight_mode`, `enable_js`. Fight Mode is mutually exclusive with Super Bot Fight Mode -- zones on SBFM plans manage the `sbfm_*` fields instead. Cloudflare refuses to enable Fight Mode while the zone's JavaScript detections are off ("cannot enable Fight_Mode while EnableJS is disabled", measured live): when enabling from scratch, declare `enable_js: true` alongside `fight_mode: true`. Once the zone's detections are on, `fight_mode` alone applies fine.
- **Pro/Business (Super Bot Fight Mode):** `sbfm_definitely_automated`, `sbfm_likely_automated` (Business+), `sbfm_verified_bots`, `sbfm_static_resource_protection`, `optimize_wordpress`.
- **Enterprise Bot Management:** `auto_update_model`, `suppress_session_score`, `bm_cookie_enabled`, `jsd_api_results_enabled`. (`enable_js` was long documented in this family but is writable on every plan -- measured live on a free zone.)
- **AI and crawler controls:** `ai_bots_protection`, `crawler_protection`, `content_bots_protection`, `cf_robots_variant`, `is_robots_txt_managed`, the per-category policies `ai_training`, `ai_user` and `aisearch`, `bot_preference_sync_enabled`, the per-agent `ai_agents` actions, and `ai_bots_migration_opt_out`.

Blocking `sbfm_verified_bots` blocks search indexing -- `allow` is the safe default posture. `sbfm_static_resource_protection` can catch legitimate hotlinked-asset traffic; Cloudflare's own docs caution the same.

## One AI crawler switch, or three per-category policies

`ai_bots_protection` is the single switch: block AI scrapers and crawlers everywhere, or only on pages carrying ads. `ai_training`, `ai_user` and `aisearch` are the finer-grained alternative, one robots.txt policy each for model-training crawlers, assistant and agent crawlers, and AI search crawlers. They don't combine. Writing `ai_training` switches the zone to the per-category policies, and Cloudflare resets `ai_bots_protection` to `disabled` in the same request, even when that request also sends `block`. A manifest declaring both would never converge, so validation refuses `ai_training` beside `ai_bots_protection` set to `block` or `only_on_ad_pages`. Pick one model per zone. While `ai_bots_protection` blocks, Cloudflare reports a disabled training policy as `disallow`.

`bot_preference_sync_enabled` lets Cloudflare serve robots.txt content derived from the three per-category policies. `ai_agents` is separate from both: it sets an action per personal AI agent (an agent that browses on a person's behalf), and an agent you leave out keeps its current action.

## Non-entitled zones omit fields: refresh drift

On a zone whose plan does not include a field, the API omits that field from responses entirely. The provider then refreshes a manifest that set the field as a perpetual plan diff. Manage only what the plan includes. The provider's own issue tracker records this class; it is not a Planton bug and it will not clean up on retry.

## Pairs well with

- [CloudflareIpAccessRule](../cloudflareipaccessrule/README.md) -- a static IP/ASN/country decision when scored bot traffic is the wrong tool.
- [CloudflareRuleset](../cloudflareruleset/README.md) -- skip rules for verified-bot exceptions under `content_bots_protection`.
- [CloudflareDnsZone](../cloudflarednszone/README.md) -- wire `zone_id` via `value_from`; the zone plan is what gates SBFM and Enterprise fields.
