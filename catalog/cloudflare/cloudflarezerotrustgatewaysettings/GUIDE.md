# CloudflareZeroTrustGatewaySettings guide

The judgment this guide protects you from: one component, three lifecycles -- and two provider defects the manifests must be designed around, not discovered by.

## Three lifecycles under one spec

The `settings` and `logging` surfaces are account SINGLETONS: create and update are the same PUT, and destroy is a NO-OP that abandons the live configuration. The `pac_files` rows are real resources: removing a row deletes the file. Plan teardown accordingly -- destroying this component removes PAC files but leaves every Gateway setting exactly as last applied.

## Unset means unmanaged (settings only)

A settings sub-object you don't declare is never sent -- dashboard values survive. This makes partial adoption safe, but removing a sub-object from the manifest does NOT revert it: apply the previous value explicitly. The `logging` surface is the deliberate opposite: when declared, the COMPLETE tree ships (unset switches become false, Cloudflare's default), because Cloudflare reports drift on partially-sent logging that would never converge.

## The 2211 trap: certificate before decryption

`tls_decrypt` (account-wide or per region), `fips.tls`, and deep `body_scanning` all require an ACTIVATED Gateway certificate on the account. Without one, the API rejects the write with error 2211 -- and Cloudflare's own test tooling documents accounts left erroring in that state. The certificate lifecycle is not yet a catalog kind: activate one out-of-band before flipping these switches, and flip them in a change window.

## Per-region TLS interception

`settings.regions` sets TLS decryption and the interception certificate per Data Localization Suite region, keyed by the region key (for example `eu`). Each entry overrides the account-wide `tls_decrypt` and `certificate` for the traffic Gateway processes in that region, so a regulated region can carry its own certificate or stay undecrypted. Gateway applies an entry only after the account selects that region in its Zero Trust region setting, so set the region first. The 2211 trap above holds per region: turn on a region's `tls_decrypt` only once its certificate is available at the edge; a region without a certificate falls back to the Cloudflare Root CA.

## Block-page sharing metadata is not configuration

A block page shared into this account through the Orgs API comes back with `read_only`, `source_account` and `version`: who shared it and which revision. Those are Cloudflare's echo of the sharing, not settings this account writes, so the spec does not carry them. A shared, read-only block page is managed from the account that shares it.

## The block-page drift fields

The provider has a recorded defect: `block_page.mode`, `include_context`, `suppress_footer`, and `target_uri` drop from state on refresh when absent from configuration -- its own tests accept permanent non-empty plans on them. If you manage the block page, DECLARE those four fields explicitly (even at their defaults) so refresh has nothing to drop.

## PAC slugs are URLs

A PAC file's `slug` is baked into its public download URL and forces replacement on change -- every device configured with the old URL breaks. Set the slug deliberately on day one (or accept the name-derived one the modules generate) and never touch it. The modules never leave the slug to Cloudflare: a server-generated slug is random, and at provider v5.23.0 that combination makes every subsequent plan propose recreating the file (live-measured) -- so an omitted slug becomes the file's name, lowercased with non-alphanumerics as hyphens.

## Pairs well with

- [CloudflareZeroTrustGatewayPolicy](../cloudflarezerotrustgatewaypolicy/README.md) -- the rules this panel sets the behavior for.
- [CloudflareZeroTrustDnsLocation](../cloudflarezerotrustdnslocation/README.md) -- the entry points for DNS filtering.
- [CloudflareZeroTrustOrganization](../cloudflarezerotrustorganization/README.md) -- the login half of Zero Trust.
