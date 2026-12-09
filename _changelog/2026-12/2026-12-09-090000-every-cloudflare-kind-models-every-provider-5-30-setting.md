# Every Cloudflare Kind Models Every Provider 5.30 Setting

## Why

The Cloudflare kinds ran provider 5.30, but about a hundred settings Cloudflare offers through it had no field: new Zero Trust selectors and actions, new Worker bindings and runtime controls, new alert types and filters, jurisdictions for storage, and forty-two older top-level arguments on seventeen kinds that the parity gate carried in its baseline. A person who needed one of them set it in the dashboard, and the next apply fought it. The Wrangler writer, which turns a Workers developer's `wrangler.toml` into a CloudflareWorker, refused or silently dropped the keys the kind had no field for.

## What changed in the kinds

**Zero Trust**
- **CloudflareZeroTrustAccessApplication**: Worker destinations (`worker`, `preview_worker`, `all_workers`, `all_preview_workers`, with `worker_id`), per-path `overrides` on public and Worker destinations, and the hardware-key authenticators `piv_key` and `ssh_fido2_key` for infrastructure apps. A self-hosted app may now be defined by destinations alone, without a `domain`.
- **CloudflareZeroTrustAccessGroup** and **CloudflareZeroTrustAccessPolicy**: the `service_token_tag` rule (key and value), the twenty-seventh rule type, in include, exclude and require.
- **CloudflareZeroTrustAccessIdentityProvider**: the `duo` and `passkeys` types; SAML `metadata_url`, `force_authn` and `max_sso_url_length`; Google Workspace `use_login_hint`; passkeys `login_page_auto_prompt`; the `consent` prompt.
- **CloudflareZeroTrustAccessServiceToken**: `tags` and `enabled`. **CloudflareZeroTrustAccessInfrastructureTarget**: `tags`.
- **CloudflareZeroTrustDeviceCustomProfile** and **CloudflareZeroTrustDeviceDefaultProfile**: device-credential authentication, NetBIOS over TCP/IP and uninstall protection; the custom profile's `profile_type` and `browser_extension_config`; the default profile's `description`.
- **CloudflareZeroTrustDevicePostureRule**: compliance statuses `conflict` and `configmanager`.
- **CloudflareZeroTrustGatewayPolicy**: the `forward` action with `rule_settings.forward.worker_id` (HTTP rules only), and the read-only keyboard setting for remote browser isolation (controls version `v2`).
- **CloudflareZeroTrustGatewaySettings**: `settings.regions`, TLS decryption and a certificate per Data Localization Suite region.
- **CloudflareZeroTrustMcpPortal**: `code_mode` (`off`, `opt_in`, `default_on`, `enforced`) replaces the deprecated `allow_code_mode`, which is deleted.

**Workers**
- **CloudflareWorker**: `worker_loaders`, `messaging`, `artifacts`, `k2` and `flagship` bindings; the Flagship `app_id` moves to the Flagship binding and is deleted from the AI Search binding; Durable Object `retry`; `code_update_strategy`; observability `agents`, `issues` and `redact_query_string`; log, trace and agent `persist` become optional (sent only when set, so an explicit `false` is kept and an unset value takes Cloudflare's default); custom domain `enabled` and `previews_enabled`; `bindings_inherit`; `force`; `files`, the extra multipart parts (modules, Wasm, data) named by part, each inline or from an R2 object; R2 jurisdiction `us`; the dispatch outbound Worker's `entrypoint`; `assets.config.base_path`.
- **CloudflareWorkflow**: `jurisdiction` and `concurrency.limit`.
- **The Wrangler writer** maps `worker_loaders`, `flagship`, `artifacts`, `k2`, `durable_objects.code_update_strategy`, R2 jurisdiction `us`, custom-domain `enabled` and `previews_enabled`, `observability.issues`, `observability.redact_query_string` and `assets.base_path`. A `false` on a custom domain or observability setting is now honored, not dropped.

**Edge operations**
- **CloudflareAiGateway**: guardrail category `s14`, `multiprovider_enabled`, `byok_only`, `log_classification`, billing mode `unified`.
- **CloudflareBotManagement**: `ai_agents`, `ai_training`, `ai_user`, `aisearch`, `bot_preference_sync_enabled`, `jsd_api_results_enabled`, `ai_bots_migration_opt_out`. `is_robots_txt_managed` becomes a plain field, because the provider resets it whenever it is left out.
- **CloudflareLogpushJob**: the full dataset list at the pin (`ai_gateway_events`, `account_abuse_protection_events`, `magic_bgp_logs` added) and `filter_attack_traffic`.
- **CloudflareNotificationPolicy**: the twenty-two new alert types and ten filters (alert-trigger windows, threshold and operator, check and query IDs, source, execution interval, total spend, service token).
- **CloudflareRuleset**: `webmcp_enabled` and `webmcp_packs` on `set_config` rules.
- **CloudflareCustomHostname**: `ssl.wildcard` is sent only when set. **CloudflareZoneTlsSettings**: CA hostname associations take unique, lowercase hostnames.

**Storage and data**
- **CloudflareD1Database**: jurisdiction `us`. **CloudflareKvNamespace**: `jurisdiction` and `mode`. **CloudflareQueue**: `jurisdiction`. **CloudflareWorkersKvPair**: `expiration` and `expiration_ttl`.
- **CloudflareHyperdriveConfig**: `integration` (a PlanetScale database chosen at create), with `origin` now optional and exactly one of the two required.
- **CloudflareLoadBalancerPool**: `health_sources`. **CloudflareSecretsStore**: `force`, and its docs say a non-empty store's delete is refused unless it is set.

## Field deletions and renumbering

- `CloudflareZeroTrustMcpPortalSpec.allow_code_mode` (field 6) is deleted; `code_mode` takes number 6 as a string.
- `CloudflareWorkerAiSearchBinding.app_id` (field 4, the last) is deleted.
- Presence changes: `CloudflareCustomHostnameSsl.wildcard`, the Worker's log and trace `persist`, and `CloudflareBotManagementSpec.is_robots_txt_managed`.

## What changed in the accounting

- Every Cloudflare kind is at total accounting: the gate reads 66 of 66 and the seventeen Cloudflare kind entries leave the baseline. The import catalog declares the write-only parameters a blind import cannot restore (a Worker's `force` and `bindings_inherit`, a KV pair's `expiration_ttl`, a secrets store's `force`, a workflow's `concurrency`).
- The parity check measures each resource's top-level arguments. Settings nested inside a Cloudflare argument's attributes are modeled here wherever the provider's 5.30 schema added or changed them, but the check does not yet count them.

## What the lanes taught

- **CloudflareZeroTrustAccessPolicy** refuses a `service_token_tag` rule unless the decision is `non_identity`: Cloudflare answers "rule can only be used in non_identity policies", so the spec says so before an apply does.
- **CloudflareZeroTrustDeviceDefaultProfile** sends its `description` always: the singleton's update skips a null, so only an empty string clears a description set in the dashboard.
- The KV pair's absence check waits out Cloudflare's propagation (a deleted value can read back for up to a minute).

## Proof

- Both engines, live on the test account, every Terraform lane with its import round-trip, at provider 5.30:
  - Zero Trust: access application (public overrides, self-hosted, bookmark), access group (a tag rule), access policy (the new non-identity tag arm, deny-require, minimal), identity provider (Duo, GitHub), service token (tags and disabled), infrastructure target (tags), device default and custom profiles (the three toggles, description), posture rule, gateway policy and gateway settings, MCP portal (code mode).
  - Workers: CloudflareWorker (inline files with a JS module, a Wasm module and a text part; query-string redaction, Issues and persistence off; a deferred code update strategy with strict bindings inherit and force; custom-domain toggles on the e2e zone) and CloudflareWorkflow (concurrency, an EU jurisdiction).
  - Storage and edge: KV namespace (an EU jurisdiction), KV pair (a TTL), queue (an EU jurisdiction), D1, secrets store, bot management (the AI crawler policies, Bot Preference Sync and the five agents), notification policy (a billing budget alert), ruleset (a WebMCP set_config rule), zone TLS settings.
- Offline plans, each with Cloudflare's refusal recorded in the kind's profile: browser-extension device profiles (403 code 2615), Agents observability (an account feature), the Worker Loader binding (a paid Workers plan), custom hostnames (no Cloudflare for SaaS quota, code 1404), load balancer pool health sources (no Load Balancing on the account), the Hyperdrive PlanetScale integration (no linked account), Gateway regions (the TLS-decryption hazard), the Messaging, Artifacts, K2 and Flagship bindings, Durable Object retry, a dispatch outbound entrypoint, Logpush's attack filter, and the AI gateway.
- `make protos` (Java stubs and the protovalidate-java CEL conformance gate), `buf breaking` against v0.6.67 (0 blocking; the advisories are the two deletions and the three presence changes above), the e2e build and vet, the catalog bundle and schemas, the guards, `validate-refs --check`, `secret-coverage --check`, every package CI tests, and `node --test` on the Wrangler writer.
