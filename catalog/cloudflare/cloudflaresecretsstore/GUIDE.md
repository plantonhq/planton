# CloudflareSecretsStore guide

The judgment this guide protects you from: the store is a one-per-account singleton that every secret, Worker binding and AI Gateway key in the account hangs from -- it is permanent infrastructure wearing a small spec.

## One per account: create once, adopt otherwise

Cloudflare allows a single Secrets Store per account. A create against an account that already has one (dashboard-created, or another team's) fails at the API with error 1003 `maximum_stores_exceeded` (live-measured). The correct move is adopt-by-import (`{account_id}/{store_id}`), never a second create. With OpenTofu, adopting a store does not work yet: the import succeeds, then the first apply fails with "inconsistent result after apply" on `force` ([#656](https://github.com/plantonhq/planton/issues/656)). In an organization, decide early WHICH manifest owns the store -- everything else references it. One more trap: Cloudflare may have auto-provisioned an EMPTY `default_secrets_store` on your account long before you ever used the product -- that placeholder occupies the only slot, so your first managed create can fail on an account that "never used" Secrets Store. If it is genuinely empty, deleting it frees the slot; otherwise adopt it.

## `force` decides whether a store with secrets can be deleted

Cloudflare refuses (409) to delete a store that still holds secrets, unless the delete carries `force`. That makes `force` the single choice that decides what destroy (and any replacement) does:

- **Unset or `false` (the safe default):** a destroy or replacement of a store that holds secrets fails, and nothing is lost. Destroy the `CloudflareSecretsStoreSecret` resources first, and the store then deletes cleanly.
- **`true`:** destroy deletes every secret in the store, then the store. Every Worker binding and AI Gateway key reading from it breaks at once. Choose it for disposable environments (previews, tests) where teardown must never stall on leftover secrets.

Set `force` when the store is created. The provider treats a later change as a replacement, and that replacement deletes the old store under the setting it was created with. So turning `force` on for an existing store that holds secrets fails, and turning it on for an empty store gives the store a new ID (every reference to the old ID moves with it). An adopted store never carries `force`, because Cloudflare does not return it, so leave `force` out of the manifest of an imported store: setting it would plan a replacement.

## Renaming is replacement

Every field forces replacement. Replacing a store that holds secrets fails unless `force` was set when it was created, and with `force` the replacement deletes every secret -- every Worker binding and AI Gateway key breaks at once. Pick a boring, permanent name ("account-secrets") and never touch it. If you truly must rename: re-create every secret under a new store and re-point every consumer first.

## Destroy last, if ever

The store's blast radius is every secret it holds. In teardown flows, destroy secrets and their consumers first; leave the store for the very end -- or leave it standing, it is free.

## Pairs well with

- [CloudflareSecretsStoreSecret](../cloudflaresecretsstoresecret/README.md) -- the secrets inside the store, each rotating on its own cadence.
- [CloudflareWorker](../cloudflareworker/README.md) -- secrets-store bindings that read secrets at runtime.
- [CloudflareAiGateway](../cloudflareaigateway/README.md) -- BYO-keys authentication backed by this store.
