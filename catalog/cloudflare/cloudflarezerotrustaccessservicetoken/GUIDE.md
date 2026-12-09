# CloudflareZeroTrustAccessServiceToken guide

The judgment this guide protects you from: the client secret is shown twice in the token's life -- at create, and at each rotation -- and never again. If you did not capture it, the token still exists and policies still match its ID, but no client can authenticate until you rotate.

## Capture the secret in the same change that creates the token

`client_secret` is a computed, sensitive output. Cloudflare returns it on create and when `client_secret_version` changes; Read always overwrites the API response with the value already in state. Import lands with an empty secret. The operational contract is: write `status.outputs.client_id` and `status.outputs.client_secret` to your secret store before the apply is considered done. Logs must never print the secret.

## Rotation is a pair, not a version bump

`client_secret_version` and `previous_client_secret_expires_at` are both-or-neither. Setting one without the other is rejected here (the provider's AlsoRequires pair). Leaving both unset is the normal non-rotating state -- Cloudflare treats the initial secret as version 1 (the field defaults to 1 when omitted).

To rotate:

1. Increment `client_secret_version` (1 → 2 on the first rotation).
2. Set `previous_client_secret_expires_at` to when the OLD secret should die. Extend it into the future so services can migrate; set it in the past to kill a compromised secret immediately.
3. Apply. Capture the **new** `client_secret` output. The `service_token_id` and `client_id` stay the same, so Access policy `service_token` rules keep matching.

Do not destroy-and-recreate to rotate. That mints a new token ID and every policy that listed the old ID stops matching.

## Tags are how policies find tokens

A `service_token` rule lists token IDs, so every new token means editing every policy that should admit it. A `service_token_tag` rule in an Access group or policy matches any token carrying a tag key and value instead. Tag tokens by the thing a policy decides on (`team: platform`, `env: prod`), and a new token joins the right policies the moment it is created.

The declared `tags` map is the token's whole tag set. Each apply replaces the live tags with it, so an empty map removes them all, and a tag added in the dashboard is removed at the next apply unless the manifest declares it. A tag is an access-control input, so treat a tag change like a policy change: it can admit or shut out a client at once.

## Disable instead of delete

`enabled: false` stops the token from authenticating: neither the current nor the previous secret is accepted. The token keeps its ID and client ID, and policies still list it, so `enabled: true` brings it back unchanged. Use it to pause a client or contain an incident while you investigate; delete only a token you will never need again. Leaving `enabled` unset keeps whatever state the token has, so a token disabled in the dashboard stays disabled until the manifest says otherwise.

When Cloudflare reports a token's secret as leaked, it disables the token itself. Enabling it again fails with a 409 until you rotate (`client_secret_version`); rotating a leaked token discards the previous secret at once, so no grace period applies.

## Duration vs rotation

`duration` is how long the token itself is valid (`8760h` default, or `forever`). Rotation is how you replace the secret inside that lifetime. A `forever` token still needs rotation when the secret leaks.

## API-token auth on the rotation path

The provider's own rotation acceptance tests unset `CLOUDFLARE_API_TOKEN` -- "the Access service does not yet support API tokens" for that path. Measured live 2026-08-26 with an account-owned token (`cfat_`): create, rotation-at-create, destroy, and import all worked with no 403 -- the upstream caveat did not reproduce. If a 403 ever appears on a rotation apply, record the defect rather than switching the harness to a legacy key.

## Adopting an existing token (import)

Import (`accounts/{account_id}/{service_token_id}`) restores the token's identity, name, duration, tags and enabled state -- but never `client_secret`: Cloudflare returns it only at create and rotation, so an adopted token's secret is unrecoverable by design. If you need a usable credential after adoption, rotate (increment `client_secret_version` with a `previous_client_secret_expires_at`) and capture the fresh secret from the output. The first post-import apply re-asserts `client_secret_version` (and the expiry, if set) from configuration -- a no-op write, since rotation only triggers when the version increases past the token's real one (measured live 2026-08-26).

## Pairs well with

- [CloudflareZeroTrustAccessPolicy](../cloudflarezerotrustaccesspolicy/README.md) -- a `service_token` include rule that lists this token's ID, or a `service_token_tag` rule that matches its tags.
- [CloudflareZeroTrustAccessGroup](../cloudflarezerotrustaccessgroup/README.md) -- a reusable group of tokens selected by tag.
- [CloudflareZeroTrustAccessApplication](../cloudflarezerotrustaccessapplication/README.md) -- the app the machine client calls.
- [CloudflareZeroTrustAccessIdentityProvider](../cloudflarezerotrustaccessidentityprovider/README.md) -- human sign-in, the other door.
