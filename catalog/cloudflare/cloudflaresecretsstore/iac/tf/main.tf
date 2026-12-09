# Cloudflare account-level Secrets Store: the vault that store secrets,
# Worker bindings, and AI Gateway authentication consume from. Every argument
# is create-only (the provider's Update is an empty stub and every field
# forces replacement). Cloudflare refuses to delete a store that still holds
# secrets unless force is in effect, so a destroy or a replacement of a
# non-empty store fails without it and cascade-deletes its secrets with it.
# Cloudflare also allows only one store per account: if one already exists
# (e.g. dashboard-created), this create fails and the existing store should
# be adopted by import instead.
resource "cloudflare_secrets_store" "main" {
  account_id = var.spec.account_id
  name       = var.spec.name

  # Delete-time query parameter, never returned by Cloudflare; sent only
  # when set (null keeps the provider default, false).
  force = var.spec.force
}
