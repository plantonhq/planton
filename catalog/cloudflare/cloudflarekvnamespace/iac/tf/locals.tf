locals {
  # Namespace configuration
  namespace_name = var.spec.namespace_name
  account_id     = var.spec.account_id

  # Create-time choices; empty means unset, sent as null (no residency
  # constraint, a classic namespace).
  jurisdiction = try(var.spec.jurisdiction, "") != "" ? var.spec.jurisdiction : null
  mode         = try(var.spec.mode, "") != "" ? var.spec.mode : null
}
