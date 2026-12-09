# Cloudflare Workers KV namespace. Jurisdiction and mode are create-time
# choices: the provider replaces the namespace when either changes.
resource "cloudflare_workers_kv_namespace" "main" {
  account_id   = local.account_id
  title        = local.namespace_name
  jurisdiction = local.jurisdiction
  mode         = local.mode
}
