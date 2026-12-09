# CloudflareZeroTrustDeviceDefaultProfile guide

The judgment this guide protects you from: this is the ACCOUNT-WIDE default for every enrolled device, all three of its surfaces survive destroy, and one of them replaces a list Cloudflare seeded for you.

## Destroy reverts nothing, on any surface

The profile is a settings singleton (PATCH upsert, no delete), the fallback list's destroy is a no-op, and the certificate toggle has no delete at all. Removing this resource abandons the last-applied state -- devices keep behaving as configured. To actually revert, apply the values you want; never assume a destroy cleaned up.

## The fallback list is full-replacement -- and Cloudflare pre-seeded it

Every account ships with a default local-domain fallback list (localhost, home.arpa, and kin). The moment `fallback_domains` is declared, YOUR list replaces the whole thing -- including those seeded rows. Fetch the current list first (`GET accounts/{id}/devices/policy/fallback_domains`), fold the rows you want to keep into the manifest, and only then apply. Declaring one row does not add a row; it deletes everything else.

## switch_locked and allowed_to_leave are lock-in levers

`switch_locked: true` removes users' ability to turn WARP off; `allowed_to_leave: false` removes their ability to unenroll. Together they hard-lock the fleet. Roll them out after split-tunnel and fallback routing are proven, not before -- a bad route with a locked switch is a helpdesk incident on every device at once.

## The certificate toggle is zone-scoped, permanent -- and needs a user credential

`zone_certificates` enables WARP client certificate provisioning on ONE zone (the one surface here that is not account-scoped). Cloudflare offers no delete and no import for it: to turn it off, apply `enabled: false` -- removing the block leaves it however it last was.

The endpoint also refuses ACCOUNT-OWNED API tokens outright -- both reads and writes answer 401 code 1039 "malformed actor email claim" (measured live 2026-08-27). If your deployment authenticates with an account-owned token (the `cfat_` kind), any apply that declares `zone_certificates` fails at this call; use a user-owned token or an API key + email for profiles that manage the toggle.

## Some fields quietly reset account state when left unset

- `tunnel_protocol`: leaving it empty does not preserve the account's current protocol -- the provider sends an empty value by default, resetting the account to Cloudflare's default protocol (measured live: an apply that omitted the field blanked an account's `masque` setting). Declare it explicitly on any account running a non-default protocol.
- `description`, `enable_device_credential_authentication`, `enable_netbt` and `uninstall_protection`: the manifest owns them. An empty description clears one set in the dashboard, and the three toggles are always sent, false unless declared. Before adopting a profile, copy any of them the dashboard turned on into the manifest.
- The rest of the toggle and timer body (`switch_locked`, `allowed_to_leave`, `captive_portal`, and kin): the modules send only what you set, but the provider resets an unset one to Cloudflare's default. Copy every value the dashboard changed into the manifest before the first apply.
- `dns_search_suffixes`: the list is fully managed -- an empty declaration clears whatever list the account carries, exactly like the fallback list below. Fold existing rows into the manifest before the first apply.

## Device credentials, NetBT and uninstall protection

`enable_device_credential_authentication: true` lets WARP re-authenticate users silently with their Microsoft Entra device credentials instead of opening a browser; it only helps on Entra-joined devices signing in through an Entra identity provider. `enable_netbt` turns on NetBIOS over TCP/IP on the Windows WARP interface; it is off by default for security, so enable it only for legacy name resolution that needs it. `uninstall_protection` makes uninstalling WARP on Windows require an override code, which pairs with `switch_locked` and `allowed_to_leave: false` when you hard-lock a fleet.

## exclude and include are modes, not filters to combine

A profile runs in exclude mode (everything tunnels except the list) or include mode (nothing tunnels except the list). The spec enforces the exclusivity; when switching modes, remember the semantics of every existing entry invert.

## Pairs well with

- [CloudflareZeroTrustDeviceCustomProfile](../cloudflarezerotrustdevicecustomprofile/README.md) -- group-specific overrides of this baseline.
- [CloudflareZeroTrustDevicePostureRule](../cloudflarezerotrustdeviceposturerule/README.md) -- the health checks Access and Gateway policies demand from these devices.
- [CloudflareZeroTrustTunnelVirtualNetwork](../cloudflarezerotrusttunnelvirtualnetwork/README.md) -- the networks `virtual_networks` scopes device access to.
