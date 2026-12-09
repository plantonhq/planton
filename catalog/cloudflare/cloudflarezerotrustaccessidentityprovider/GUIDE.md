# CloudflareZeroTrustAccessIdentityProvider guide

The judgment this guide protects you from: the provider type is a one-way door, and the SCIM secret is shown once. Pick the type deliberately, and capture `scim_secret` the moment SCIM is enabled -- Cloudflare will not show it again.

## Type is immutable: changing it replaces the provider

Cloudflare's `type` field RequiresReplace. A rename from `github` to `okta` is not an update -- it is a new identity provider with a new ID. Every Access policy rule that referenced the old `identity_provider_id` (azure_ad, github_organization, gsuite, okta, saml, oidc, login_method, auth_context) now points at a deleted object. The discipline is: create a second provider, attach policies to the new ID, then destroy the old one.

The spellings are Cloudflare's own. `azureAD` and `google-apps` are not typos. Lowercasing them fails validation here instead of failing at the API.

## Config is a union; the wrong field is a validation error

The provider's ConfigValidators are empty. Per-type gating (`directory_id` only on `azureAD`, `auth_url` only on `oidc`, SAML fields only on `saml`) is ours. A GitHub provider with `okta_account` set is rejected at manifest validation, not after a confusing API error.

`onetimepin` is the empty-config type. The module still sends Cloudflare the empty config object it expects -- omit `config` in the spec, do not invent a dummy client id.

`issuer_url` is shared by two types: on `saml` it is the IdP entity ID, on `duo` it is the issuer from Duo's Generic OIDC relying-party metadata. Every other type rejects it.

`enable_encryption` on a SAML provider requires `saml_certificate_set_id`. The certificate set is created out-of-band via the Access SAML-certificate API; this kind does not mint it.

## SAML signing certificates: paste them or point at the metadata

A SAML provider verifies the IdP's signed responses with its certificates. `idp_public_certs` pastes them, and they go stale the day the IdP rotates its signing key: sign-in fails until someone updates the provider. `metadata_url` points Access at the IdP's HTTPS metadata document instead, and Access reads the current certificates from it, so a rotation needs no change here. Prefer `metadata_url` when the IdP publishes metadata; the two are mutually exclusive.

`force_authn` asks the IdP to make users sign in again on every Access login, even with a live IdP session: stronger assurance, more friction. `max_sso_url_length` matters only for an IdP that rejects long redirect URLs: above the limit, Access keeps the RelayState itself and sends the IdP a short nonce.

## Duo, passkeys and the Workspace login hint

`duo` connects Duo's Generic OIDC application: copy the client ID, client secret and issuer URL from Duo's relying-party metadata into `client_id`, `client_secret` and `issuer_url`.

`passkeys` lets users sign in with a passkey registered with Cloudflare Access, with no external IdP. `login_page_auto_prompt: true` makes the login page ask for the passkey as soon as it opens. It defaults to false and is always sent, so a value switched on in the dashboard is reset unless the manifest declares it.

`use_login_hint` (Google Workspace only) passes the email a user already signed in to Access with to Google as a hint, so Google preselects that account. It applies only when exactly one remembered email matches the Workspace domain.

## The SCIM secret is create-only

Enabling `scim_config` mints a bearer token. Cloudflare returns it on that create (and when `enabled` flips from false/null to true) and redacts it on every later read. Import cannot recover it. Capture `status.outputs.scim_secret` into a secret store in the same change that turns SCIM on. If you lose it, refresh via the Access API's `refresh_scim_secret` endpoint -- do not destroy and recreate the provider just to see the secret again (that changes the provider ID).

`scim_config` is forbidden on `onetimepin`. Cloudflare rejects the combination; validation does too.

## One-time PIN is an account singleton

Cloudflare allows exactly ONE `onetimepin` provider per account: a second create is refused with 409 "access.api.error.conflict: a onetimepin connection already exists" (measured live 2026-08-26). If your account already uses email-PIN login, do not declare a new one -- adopt the existing provider by import (`accounts/{account_id}/{identity_provider_id}`) and manage it from there. The historical worry that the OTP endpoint rejects API-token auth on update (the provider's own OTP tests unset `CLOUDFLARE_API_TOKEN`) did not reproduce for account-owned tokens on create; if an update ever 403s, record the defect rather than switching credentials.

## Adopting an existing provider (import)

Import restores the provider's identity and settings but never its secrets: `config.client_secret` comes back null (Cloudflare redacts it) and `scim_config.secret` is minted once and never re-readable. Keep the real client secret in your configuration -- the first post-import apply re-asserts it, a no-op write against the provider's actual state (measured live 2026-08-26).

## Read-only is a latch, not a suggestion

`read_only: true` tells Cloudflare to refuse API updates and deletes. Clearing it takes an explicit apply. Use it on the corporate IdP you cannot afford to delete from a bad pull request.

## Pairs well with

- [CloudflareZeroTrustAccessApplication](../cloudflarezerotrustaccessapplication/README.md) / [CloudflareZeroTrustAccessPolicy](../cloudflarezerotrustaccesspolicy/README.md) -- the doors and guards that consume `identity_provider_id`.
- [CloudflareZeroTrustAccessServiceToken](../cloudflarezerotrustaccessservicetoken/README.md) -- machine credentials, not human sign-in.
- [CloudflareDnsZone](../cloudflarednszone/README.md) -- `zone_id` via `valueFrom` for a zone-scoped provider.
