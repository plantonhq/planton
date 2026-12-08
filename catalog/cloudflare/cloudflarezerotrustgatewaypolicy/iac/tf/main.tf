# Cloudflare Gateway policy: a filter over employee traffic (DNS, HTTP, or
# network) plus the action taken when it matches.
#
# `enabled` DEFAULTS TO FALSE at Cloudflare; the spec models it explicitly so a
# policy is never silently inert. Every optional block (expiration, schedule,
# rule_settings) is sent exactly as the spec declares it: the provider manages
# only what the configuration sets, so leaving a block out removes it from the
# policy on the next apply.
resource "cloudflare_zero_trust_gateway_policy" "main" {
  account_id = var.spec.account_id

  name        = var.spec.name
  action      = var.spec.action
  description = var.spec.description != "" ? var.spec.description : null

  filters = local.filters

  # Explicit pass-through: unset inherits Cloudflare's default of FALSE.
  enabled = var.spec.enabled

  # Unset lets Cloudflare assign a precedence; lower runs earlier.
  precedence = var.spec.precedence

  # Wirefilter expressions. The API reformats them before storing; if the plan
  # shows drift, adopt the API-returned form.
  traffic        = var.spec.traffic != "" ? var.spec.traffic : null
  identity       = var.spec.identity != "" ? var.spec.identity : null
  device_posture = var.spec.device_posture != "" ? var.spec.device_posture : null

  expiration = local.expiration
  schedule   = local.schedule

  rule_settings = local.rule_settings
}
