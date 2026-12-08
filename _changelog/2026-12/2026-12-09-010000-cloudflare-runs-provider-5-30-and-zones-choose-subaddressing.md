# Cloudflare Runs Provider 5.30, and a Zone Chooses Its Subaddressing

## Why

The catalog's Cloudflare kinds ran cloudflare/cloudflare 5.28.0 while 5.30.0 was out. Between the two, Cloudflare removed the gateway policy's Audit SSH settings and the DNS settings' `foundation_dns`, turned a Worker's outbound params into objects, made an MCP portal's servers an ordered list, stopped computing a gateway policy's rule settings, schedule and expiration, and made the Email Routing settings write subaddressing at last. The Pulumi modules bridged the same release through pulumi-cloudflare v6.23.1. A Worker set to targeted placement could not be written at 5.30, and a zone's subaddressing could only be changed in the dashboard.

## What changed in the kinds

- **Every Cloudflare module requires `~> 5.30`**, the canonical lock names 5.30.0, and the generated per-resource Pulumi SDK moves to pulumi-cloudflare v6.25.0, which bridges exactly 5.30.0.
- **CloudflareEmailRoutingZone** gains `support_subaddress`, an optional bool: unset keeps the zone's value at Cloudflare (so an adopted zone imports with no change), true and false set it. The modules send it only when it is set, and read the `status` output from the zone's settings after the apply, because the write that sets subaddressing answers without the status.
- **CloudflareZeroTrustGatewayPolicy** loses `rule_settings.audit_ssh` and its message; `RuleSettings` is renumbered from 3 to 27. Both modules send `rule_settings`, `schedule` and `expiration` exactly as declared, so a block left out of the manifest is removed from the policy. The action comment now says what `on` and `off` are (Do Inspect and Do Not Inspect for http rules).
- **CloudflareDnsZone** no longer ignores `foundation_dns`, which the provider no longer has.
- **CloudflareWorker** sends each outbound param as the provider's `{name}` object (the spec keeps a list of names), and placement gains `target`: one of a cloud `region`, a `hostname` or a `host:port`, required exactly when the mode is `targeted`.
- **CloudflareLoadBalancer** gains `pool_sets`: ordered, first-match pool sets that match by topology (or everything, `match_all`) and route to pools of their own or answer with a fixed response. The list is always sent whole, so removing the last pool set removes it.
- **CloudflareOriginCaCertificate** gains `zone_id`, required exactly for a `keyless-certificate`.
- **CloudflareR2Bucket** gains `force_destroy`, held in state and applied before the destroy that empties the bucket; its permission manifest names the R2 job and object listing it uses.
- **CloudflareZeroTrustAccessPolicy** gains `policy_resolution_account_id`, **CloudflareZeroTrustDnsLocation** `dns64_enabled`, and **CloudflareZeroTrustOrganization** `disable_end_user_app_creation` (both always sent, because the provider defaults them to false).
- **CloudflareSecretsStoreSecret**'s `scopes` becomes optional (empty inherits the store's scopes) and accepts `agents`, `containers` and `websearch`.
- **The MCP portal, notification webhook and tunnel** say what 5.30 does: server rows keep their order, a new webhook URL or secret replaces the destination, and removing a tunnel's last ingress rule clears its remote configuration.

## What changed in the accounting

- The parity schema is 5.30.0. The provider block's `rps`, `retries`, `min_backoff` and `max_backoff` are recorded exclusions (client pacing with the provider's defaults), the twenty new GA resources have recorded dispositions, and Turnstile's closed baseline entry is gone. The public parity report reads total accounting for every touched kind.
- Every Cloudflare OpenTofu module is formatted, and the vocabulary gate no longer scans the generated SDK, whose comments are Pulumi's and Cloudflare's words.

## Proof

- Both engines, live on the test account, every Terraform lane with its import round-trip:
  - CloudflareEmailRoutingZone (subaddressing on, then off) and CloudflareDnsZone (three scenarios).
  - On the test account's new Zero Trust organization: CloudflareZeroTrustGatewayPolicy (its first converging Terraform lanes, so the kind leaves its deferral), CloudflareZeroTrustMcpPortal, CloudflareZeroTrustTunnel, CloudflareZeroTrustAccessPolicy, CloudflareZeroTrustDnsLocation and CloudflareZeroTrustOrganization.
  - CloudflareWorker and CloudflareSecretsStoreSecret.
- Two import normalizations at 5.30 are now declared: a Worker's observability values equal to Cloudflare's defaults (the kind's import map) and the Zero Trust organization's `service_token_inactivity` (the provider's import catalog).
- Offline: `tofu validate` on all 66 modules, OpenTofu plans of the load balancer's pool sets and the Worker's params and targeted placement, and Pulumi previews of every changed kind.
- `buf breaking` against v0.6.66: 0 blocking; the advisories are the `audit_ssh` deletion and the `RuleSettings` renumbering.
