# Account vault

The account's single Secrets Store under a boring, permanent name. Cloudflare allows exactly one store per account and every field is create-only -- this is permanent infrastructure, created once and never renamed.

**When to use it:** the first time any Worker binding or AI Gateway in the account needs a shared secret.

**What to change:** only the `account_id`. Keep the name unremarkable and stable -- renaming replaces the store, which fails while it holds secrets (the preset leaves `force` unset, so Cloudflare refuses to delete a store with secrets). If your account already has a store, adopt it by import instead of applying this preset.
