# CloudflareBotManagement

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `cloudflare.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

CloudflareBotManagementSpec manages a zone's Bot Management configuration --
the singleton switchboard deciding how Cloudflare treats automated traffic,
from the free Bot Fight Mode toggle through Super Bot Fight Mode's per-category
actions up to the Enterprise Bot Management knobs and the AI-crawler controls.

Almost every field is presence-tracked: left unset it is NOT MANAGED, the
module never sends it, and the zone keeps whatever value it already carries.
Two fields are the exception, because Cloudflare's provider gives them a
default of false and sends it whenever they are left out:
is_robots_txt_managed and ai_bots_migration_opt_out are always sent, so a
value set in the Cloudflare dashboard is reset to false on the next apply
unless this manifest declares it.

The configuration is a zone singleton with NO DELETE at Cloudflare --
destroying this resource abandons the last-applied values rather than
reverting them (Cloudflare's own tooling warns the same). To retire a
setting, set it to its off value and apply BEFORE destroying.

Fields are gated by the zone's plan, in four families:
  - Free: fight_mode.
  - Pro/Business (Super Bot Fight Mode): sbfm_definitely_automated,
    sbfm_likely_automated (Business+), sbfm_verified_bots,
    sbfm_static_resource_protection, optimize_wordpress.
  - Enterprise Bot Management: auto_update_model, suppress_session_score,
    enable_js, bm_cookie_enabled, jsd_api_results_enabled.
  - AI & crawler controls (plan-independent rollout): ai_bots_protection,
    crawler_protection, content_bots_protection, cf_robots_variant,
    is_robots_txt_managed, ai_training, ai_user, aisearch,
    bot_preference_sync_enabled, ai_agents, ai_bots_migration_opt_out.
Setting a field the zone's plan does not include fails at the API, not here --
the plan walls are Cloudflare's, and they move; the families above are the
provider-documented grouping.

## Example

```yaml
# A complete, protovalidate-valid CloudflareBotManagement example: the free
# Bot Fight Mode toggle plus the AI-crawler controls and the personal-agent
# actions. SBFM and Enterprise
# fields are omitted -- set them only on zones whose plan includes them (the
# API rejects fields the plan does not carry).
apiVersion: cloudflare.planton.dev/v1alpha1
kind: CloudflareBotManagement
metadata:
  name: bot-management-posture
spec:
  zone_id:
    value: "0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d"
  fight_mode: true
  # Cloudflare requires the zone's JS detections on before Fight Mode enables.
  enable_js: true
  ai_bots_protection: block
  crawler_protection: enabled
  is_robots_txt_managed: true
  ai_agents:
    openai_agent: block
    google_agent: block
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.zoneId` | `string \| valueFrom` | yes |  | CloudflareDnsZone (`status.outputs.zone_id`) |
| `spec.fightMode` | `bool` |  |  |  |
| `spec.sbfmDefinitelyAutomated` | `string` |  |  |  |
| `spec.sbfmLikelyAutomated` | `string` |  |  |  |
| `spec.sbfmVerifiedBots` | `string` |  |  |  |
| `spec.sbfmStaticResourceProtection` | `bool` |  |  |  |
| `spec.optimizeWordpress` | `bool` |  |  |  |
| `spec.autoUpdateModel` | `bool` |  |  |  |
| `spec.suppressSessionScore` | `bool` |  |  |  |
| `spec.enableJs` | `bool` |  |  |  |
| `spec.bmCookieEnabled` | `bool` |  |  |  |
| `spec.aiBotsProtection` | `string` |  |  |  |
| `spec.crawlerProtection` | `string` |  |  |  |
| `spec.contentBotsProtection` | `string` |  |  |  |
| `spec.cfRobotsVariant` | `string` |  |  |  |
| `spec.isRobotsTxtManaged` | `bool` |  |  |  |
| `spec.aiAgents` | `CloudflareBotManagementAiAgents` |  |  |  |
| `spec.aiAgents.anthropicAgent` | `string` |  |  |  |
| `spec.aiAgents.googleAgent` | `string` |  |  |  |
| `spec.aiAgents.instinct` | `string` |  |  |  |
| `spec.aiAgents.muse` | `string` |  |  |  |
| `spec.aiAgents.openaiAgent` | `string` |  |  |  |
| `spec.aiTraining` | `string` |  |  |  |
| `spec.aiUser` | `string` |  |  |  |
| `spec.aisearch` | `string` |  |  |  |
| `spec.botPreferenceSyncEnabled` | `bool` |  |  |  |
| `spec.jsdApiResultsEnabled` | `bool` |  |  |  |
| `spec.aiBotsMigrationOptOut` | `bool` |  |  |  |

## Field Details

### spec.zoneId

`string | valueFrom` · required

The zone whose Bot Management configuration is managed.
When using value_from, defaults to CloudflareDnsZone kind and status.outputs.zone_id field path.

- references: CloudflareDnsZone (`status.outputs.zone_id`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: CloudflareDnsZone, name: <that resource's name>, fieldPath: status.outputs.zone_id}} -- a bare string does not parse

### spec.fightMode

`bool` · optional (explicit presence)

Bot Fight Mode (free plans): challenge requests matching known bot patterns.
Mutually exclusive with Super Bot Fight Mode at Cloudflare -- zones on SBFM
plans manage the sbfm_* fields instead. Cloudflare refuses to enable Fight
Mode while the zone's JavaScript detections are off (400 code 10400 "cannot
enable Fight_Mode while EnableJS is disabled", measured live 2026-08-27):
when enabling from scratch, declare enable_js: true alongside. A zone whose
JS detections are already on accepts fight_mode alone -- the constraint is
zone-state-dependent, which is why it is not a validation rule here.

### spec.sbfmDefinitelyAutomated

`string` · optional (explicit presence)

Super Bot Fight Mode: action on requests Cloudflare scores as DEFINITELY
automated. Pro plans and above.

- rule: {"string":{"in":["allow","block","managed_challenge"]}}

### spec.sbfmLikelyAutomated

`string` · optional (explicit presence)

Super Bot Fight Mode: action on requests Cloudflare scores as LIKELY
automated. Business plans and above.

- rule: {"string":{"in":["allow","block","managed_challenge"]}}

### spec.sbfmVerifiedBots

`string` · optional (explicit presence)

Super Bot Fight Mode: action on verified bots (search-engine crawlers and
other bots Cloudflare has verified). Blocking verified bots blocks search
indexing -- allow is the safe default posture.

- rule: {"string":{"in":["allow","block"]}}

### spec.sbfmStaticResourceProtection

`bool` · optional (explicit presence)

Super Bot Fight Mode: extend protection to static resources (images, CSS,
JS). Can block legitimate hotlinked-asset traffic -- Cloudflare's own docs
caution that static protection may catch real users.

### spec.optimizeWordpress

`bool` · optional (explicit presence)

Super Bot Fight Mode: tune protections for WordPress sites (loopback
requests, wp-cron and kin).

### spec.autoUpdateModel

`bool` · optional (explicit presence)

Enterprise Bot Management: automatically adopt new bot-detection ML models
as Cloudflare releases them.

### spec.suppressSessionScore

`bool` · optional (explicit presence)

Enterprise Bot Management: stop tracking the session's highest bot score in
the Bot Management cookie.

### spec.enableJs

`bool` · optional (explicit presence)

Run Cloudflare's lightweight invisible JavaScript detections to sharpen bot
scoring. Writable on every plan (measured live on a free zone 2026-08-27,
despite older docs labeling it Enterprise-only) and REQUIRED to be on
before or with fight_mode -- see that field's pair rule.

### spec.bmCookieEnabled

`bool` · optional (explicit presence)

Enterprise Bot Management: allow the Bot Management cookie to be placed on
end-user devices (Cloudflare defaults this to true).

### spec.aiBotsProtection

`string` · optional (explicit presence)

AI crawler control: block AI scrapers and crawlers. only_on_ad_pages limits
the block to pages carrying ads. The per-category policies (ai_training,
ai_user, aisearch) are the finer-grained alternative: writing ai_training
resets this setting to disabled at Cloudflare, so the two never combine
(see the spec-level rule).

- rule: {"string":{"in":["block","disabled","only_on_ad_pages"]}}

### spec.crawlerProtection

`string` · optional (explicit presence)

AI crawler control: punish AI scrapers with a link maze instead of a plain
block.

- rule: {"string":{"in":["enabled","disabled"]}}

### spec.contentBotsProtection

`string` · optional (explicit presence)

Content-bot control: block automated traffic with low bot scores, excluding
Cloudflare's safe verified-bot categories. Manage exceptions via skip rules
in a CloudflareRuleset.

- rule: {"string":{"in":["block","disabled"]}}

### spec.cfRobotsVariant

`string` · optional (explicit presence)

Robots Access Control License variant: policy_only publishes the license
policy without enforcement; off disables it.

- rule: {"string":{"in":["off","policy_only"]}}

### spec.isRobotsTxtManaged

`bool`

Serve a Cloudflare-managed robots.txt (prepended to any existing robots.txt
the origin serves). Always sent: unset means false, the provider's
default, so a managed robots.txt turned on in the Cloudflare dashboard is
turned off on the next apply unless this manifest declares true. Changes
apply in place.

### spec.aiAgents

`CloudflareBotManagementAiAgents`

Per-agent actions for the personal AI agents Cloudflare recognizes
(agents that browse on a person's behalf). Each agent left unset keeps
its current action on the zone. Changes apply in place.

- rule: ai_agents must set at least one agent (anthropic_agent, google_agent, instinct, muse or openai_agent) -- omit ai_agents to leave every agent as it is

### spec.aiAgents.anthropicAgent

`string` · optional (explicit presence)

Anthropic's agent.

- rule: {"string":{"in":["disabled","block","only_on_ad_pages"]}}

### spec.aiAgents.googleAgent

`string` · optional (explicit presence)

Google's agent.

- rule: {"string":{"in":["disabled","block","only_on_ad_pages"]}}

### spec.aiAgents.instinct

`string` · optional (explicit presence)

The agent Cloudflare lists as Instinct.

- rule: {"string":{"in":["disabled","block","only_on_ad_pages"]}}

### spec.aiAgents.muse

`string` · optional (explicit presence)

The agent Cloudflare lists as Muse.

- rule: {"string":{"in":["disabled","block","only_on_ad_pages"]}}

### spec.aiAgents.openaiAgent

`string` · optional (explicit presence)

OpenAI's agent.

- rule: {"string":{"in":["disabled","block","only_on_ad_pages"]}}

### spec.aiTraining

`string` · optional (explicit presence)

The robots.txt policy for AI model-training crawlers: disabled (no
policy), disallow (a robots.txt Disallow only), block (Disallow plus a
block at the edge), or only_on_ad_pages (the block limited to pages
carrying ads). Writing it switches the zone to per-category AI crawler
policies and resets ai_bots_protection to disabled, so it cannot be
combined with ai_bots_protection block or only_on_ad_pages. While
ai_bots_protection blocks, Cloudflare reports a disabled policy here as
disallow. Unset keeps the zone's current policy. Changes apply in place.

- rule: {"string":{"in":["disabled","disallow","block","only_on_ad_pages"]}}

### spec.aiUser

`string` · optional (explicit presence)

The robots.txt policy for AI assistant and agent crawlers that fetch
pages to answer a person's request: disabled, block, or only_on_ad_pages.
Unset keeps the zone's current policy. Changes apply in place.

- rule: {"string":{"in":["disabled","block","only_on_ad_pages"]}}

### spec.aisearch

`string` · optional (explicit presence)

The robots.txt policy for AI search crawlers that index pages for
AI-powered search: disabled, block, or only_on_ad_pages. Unset keeps the
zone's current policy. Changes apply in place.

- rule: {"string":{"in":["disabled","block","only_on_ad_pages"]}}

### spec.botPreferenceSyncEnabled

`bool` · optional (explicit presence)

Bot Preference Sync: let Cloudflare serve robots.txt content derived
from the zone's ai_training, ai_user and aisearch policies. Unset keeps
the zone's current setting. Changes apply in place.

### spec.jsdApiResultsEnabled

`bool` · optional (explicit presence)

Enterprise Bot Management: use JavaScript Detection results submitted
through the API for this zone (in addition to the in-page detections
enable_js runs). Unset keeps the zone's current setting. Changes apply in
place.

### spec.aiBotsMigrationOptOut

`bool`

Opt the zone out of Cloudflare's migration of AI-bot managed rules (a
transitional flag Cloudflare uses while it moves zones to its updated AI
bot rules). Always sent: unset means false, the provider's default, so an
opt-out recorded in the dashboard is cleared on the next apply unless
this manifest declares true. Changes apply in place.

## Validation Rules

- `spec.at_least_one_setting`: configure at least one bot-management setting -- a CloudflareBotManagement resource that manages nothing would deploy nothing
- `spec.ai_training_replaces_ai_bots_protection`: ai_training cannot be combined with ai_bots_protection block or only_on_ad_pages: writing ai_training switches the zone to the per-category AI crawler policies and Cloudflare resets ai_bots_protection to disabled, so the manifest would never converge -- use ai_bots_protection alone, or the per-category ai_training, ai_user and aisearch policies

## Outputs

Reference an output from another manifest as `valueFrom: {kind: CloudflareBotManagement, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.zone_id` | `string` | The zone whose Bot Management configuration is managed. The configuration is a zone singleton -- the zone ID is its identity (Cloudflare's rule ID for this surface IS the zone ID). |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.zoneId` | CloudflareDnsZone | `status.outputs.zone_id` |

## See Also

- [Overview](../README.md)
