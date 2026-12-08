# CloudflareEmailRoutingZone guide

Operational judgment for running Email Routing well. The README covers what each field is; this covers how the pieces interact.

## Enabling rewrites the zone's mail records

Creating this resource is the enable: Cloudflare provisions the zone's MX/SPF/DKIM records and starts accepting inbound mail for routing. If the domain already receives mail elsewhere (Google Workspace, O365), enabling Email Routing replaces that delivery path — never enable it on a zone whose mail another system must keep handling.

## Bringing a zone that already routes mail under Planton

A zone where Email Routing was turned on in the dashboard, with the CLI or by another tool can be adopted: import the settings (and the catch-all, when the manifest declares one) by the zone id. The first plan reads 0 to change on the settings, and every later apply (a new catch-all action, a rule) goes through cleanly.

## Subaddressing: leave it, or say on or off

Subaddressing delivers `user+tag@example.com` to the rule or mailbox for `user@example.com`, so one address can be handed out with a tag per sender. `supportSubaddress` has three positions. Leave it unset and the zone keeps whatever Cloudflare holds (off on a fresh zone), which is how a zone that already routes mail adopts with no change. Set `true` to turn it on, `false` to turn it off; from then on the manifest owns it, and a change made in the dashboard is reverted on the next apply.

## Destroy semantics differ per folded resource

- The settings resource is a toggle: destroy DISABLES routing (it does not "delete" an object).
- The catch-all's provider Delete is a genuine no-op — destroying the resource (or removing `catchAll` from the spec and re-applying) leaves the zone's last catch-all configuration in place on Cloudflare's side. To actually neutralize a catch-all without disabling routing, set it to a disabled drop (`enabled: false`, `actions: [{type: drop}]`) rather than deleting it.
- The managed-DNS resource's destroy removes the routing DNS records it manages.

## Catch-all actions are a list

One catch-all can forward to mailboxes AND hand a copy to an Email Worker — actions apply in order. `drop` stands alone by nature. Every `forwardTo` destination must be a VERIFIED `CloudflareEmailRoutingAddress`; Cloudflare rejects rules that forward to unverified addresses, and verification only happens through the emailed link.

## Subdomain routing rides the managed DNS records

`dnsName` targets the managed records at a subdomain (`mail.example.com`) instead of the apex — that is what makes Cloudflare accept and route mail addressed to `*@mail.example.com`. It requires `lockDnsRecords: true` because the subdomain choice lives on the managed-DNS resource; without explicit management there is nothing to carry it.

## Order of operations for a full mail setup

1. `CloudflareEmailRoutingAddress` for each real mailbox (owners click the verification links).
2. This kind, to enable routing (with the catch-all as the fallback policy).
3. `CloudflareEmailRoutingRule` per address you route explicitly — rules always run before the catch-all regardless of creation order.
