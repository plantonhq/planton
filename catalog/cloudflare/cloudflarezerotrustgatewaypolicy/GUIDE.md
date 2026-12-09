# CloudflareZeroTrustGatewayPolicy guide

The judgment this guide protects you from: a policy without `enabled: true` deploys and filters nothing, and a block left out of the manifest is removed from the live policy.

## Enabled defaults to false

Cloudflare's Gateway policy `enabled` default is false. The spec models it as proto3 optional so unset is visible, but the API still treats a missing value as disabled. Write `enabled: true` on every policy you intend to enforce. A code review that does not see that field should bounce the change.

## Precedence is yours to manage

`precedence` is optional and has no default. Omit it and Cloudflare assigns a number; two policies created that way can evaluate in an order you did not choose. Set it explicitly. Lower runs earlier.

## The manifest is the whole policy

The module sends `rule_settings`, `schedule` and `expiration` exactly as the spec declares them, and the provider manages only what it is sent. A block you leave out is removed from the live policy on the next apply, and a setting deleted from the manifest is deleted from Cloudflare. When you adopt a policy someone built in the dashboard, write every setting it carries into the manifest before the first apply.

## add_headers and override_ips drift on first apply

At provider v5.23.0, a policy whose `rule_settings` contains `add_headers` or `override_ips` shows computed-field drift **even on the first apply**. The provider's own migration tests expect a non-empty plan for those shapes. Planton's Cloudflare harness asserts apply idempotency, so those fields stay out of live proof scenarios and belong in offline plans until the defect clears. `block_page`, `check_session`, `block_reason`, and `dns_resolvers` do not have that defect.

## Wirefilter expressions are reformatted

`traffic`, `identity`, and `device_posture` are wirefilter strings. The API rewrites them before storing (whitespace, function spelling, list syntax). If a plan shows drift on an expression you did not change, the stored form is the API's, not yours -- copy the planned value back into the spec. Fighting the formatter produces a perpetual diff.

## Entitlement-gated actions fail at apply

`isolate` / `noisolate` need the Browser Isolation add-on. `egress` needs dedicated egress IPs. The apply fails on an account that lacks the entitlement; nothing is billed or upgraded through this component. Keep those actions out of a free-plan account's live path.

## Forwarding to a Worker

`action: forward` hands matching HTTP requests to a Worker named by `rule_settings.forward.worker_id`; validation requires the two together, and only on an http rule. The id is the Worker's 32-character hex public ID, not its script name or workers.dev URL. Gateway evaluates forward policies after HTTP request policies and before body inspection, picks the Worker from the first matching forward policy in precedence order, and still lets a matching block policy win. Worker errors fail closed: the user's request is not sent on unmodified. Gateway resolves the Worker when the policy is saved and does not disable the policy if the Worker is deleted, so retarget or delete forward policies before you delete their Worker.

## Read-only keyboard in isolated sessions

Under `biso_admin_controls` version `v2`, `keyboard: enable_read_only_actions` lets users find, copy, print, zoom and select-all in an isolated page while every other keystroke is kept from it; copy and print still follow their own controls. Cloudflare accepts the value only with `version: v2` declared, and validation enforces that.

## Filter is singular here

Cloudflare models `filters` as a list whose description says it can only contain a single value -- and then does not enforce the size. This spec is a singular `filter`; the module wraps it to `[filter]`. A two-element list is not expressible, which is the point: the API is the one that would misbehave, and we do not offer the footgun.

## Destroy vs disable

Destroy is a real delete. The schema carries a computed `deleted_at` the provider never reads, so a GET after delete may 404 or return a tombstone. Prefer `enabled: false` when you need a reversible off-switch -- especially for a high-precedence block that you might have to put back in a hurry.

## Pairs well with

- [CloudflareZeroTrustList](../cloudflarezerotrustlist/README.md) -- put shared domains/IPs in a list and reference the list ID from `traffic`.
- [CloudflareZeroTrustTunnelVirtualNetwork](../cloudflarezerotrusttunnelvirtualnetwork/README.md) -- `rule_settings.dns_resolvers.*.vnet_id`.
- [CloudflareRuleset](../cloudflareruleset/README.md) -- website WAF, not employee Gateway traffic. Different product, different kind.
