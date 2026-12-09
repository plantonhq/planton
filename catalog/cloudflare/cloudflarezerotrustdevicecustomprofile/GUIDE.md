# CloudflareZeroTrustDeviceCustomProfile guide

The judgment this guide protects you from: profile assignment is an ordering competition, and the settings body carries the same replacement semantics as the default profile.

## Precedence is a fleet-wide ordering, manage it like one

Every custom profile on the account competes in one precedence space; the LOWEST value wins for a matching device. Leave gaps (100, 200, 300...) so a future profile can slot between two existing ones without renumbering, and record the account's precedence plan somewhere the next operator will read -- two profiles with adjacent values and overlapping matches is how a device lands in the wrong split tunnel.

## The match expression fails open to the default profile

A device matching NO custom profile gets the default profile -- so a typo in `match` does not strand devices, it silently baselines them. After changing a match expression, verify a known device actually landed on this profile (the Zero Trust dashboard shows the applied profile per device) rather than trusting the apply.

## The fallback list here is per-profile, and still full-replacement

Unlike the account-default list, this profile's fallback rows apply only to its matched devices -- but the same replacement rule holds: the declared list IS the list. Rows ride the profile; deleting the profile retires them with it, so there is no separate cleanup.

## The profile type is fixed at create

`profile_type` picks the client the profile configures: `warp` (the default) or `browser_extension`, the Cloudflare One browser extension's proxy. Cloudflare sets it at create and never changes it, so changing it in the manifest replaces the profile: a new profile id, with its matched devices on the default profile until the new one exists. A browser-extension profile must declare `browser_extension_config` (whether users may turn the proxy off, and whether it is on), and a WARP profile must not; validation enforces the pairing. The WARP client settings in the body are WARP's: Cloudflare's API decides which of them a browser-extension profile accepts.

## Device credentials, NetBT and uninstall protection are always sent

`enable_device_credential_authentication` (silent re-authentication with Microsoft Entra device credentials), `enable_netbt` (NetBIOS over TCP/IP on the Windows WARP interface, off by default for security) and `uninstall_protection` (an override code to uninstall WARP on Windows) are plain switches the manifest owns: they are always sent and false unless declared, so a value turned on in the dashboard is reset on the next apply. Copy them into the manifest before adopting a profile. The rest of the toggle and timer body is sent only when set, but the provider resets an unset one to Cloudflare's default, so the same rule applies: declare every value the dashboard changed.

## Deleting a profile is a routing change, not just a removal

Matched devices immediately fall back to the default profile (or the next-lowest-precedence match). If this profile carved lab networks out of the tunnel, its deletion sends that traffic THROUGH the tunnel on every matched device at once. Treat profile deletion with the same care as profile creation.

## Pairs well with

- [CloudflareZeroTrustDeviceDefaultProfile](../cloudflarezerotrustdevicedefaultprofile/README.md) -- the baseline this profile overrides.
- [CloudflareZeroTrustDevicePostureRule](../cloudflarezerotrustdeviceposturerule/README.md) -- health checks that can gate what these devices reach.
- [CloudflareZeroTrustTunnelVirtualNetwork](../cloudflarezerotrusttunnelvirtualnetwork/README.md) -- the networks `virtual_networks` scopes device access to.
