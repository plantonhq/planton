resource "google_compute_firewall" "this" {
  name      = local.rule_name
  network   = local.network
  project   = local.project_id
  direction = local.direction
  priority  = local.priority
  disabled  = var.spec.disabled

  description = var.spec.description

  # Allow rules -- populated when action is "ALLOW".
  dynamic "allow" {
    for_each = local.action == "ALLOW" ? local.rules : []
    content {
      protocol = allow.value.protocol
      ports    = allow.value.ports
    }
  }

  # Deny rules -- populated when action is "DENY".
  dynamic "deny" {
    for_each = local.action == "DENY" ? local.rules : []
    content {
      protocol = deny.value.protocol
      ports    = deny.value.ports
    }
  }

  source_ranges           = length(var.spec.source_ranges) > 0 ? var.spec.source_ranges : null
  destination_ranges      = length(var.spec.destination_ranges) > 0 ? var.spec.destination_ranges : null
  source_tags             = length(var.spec.source_tags) > 0 ? var.spec.source_tags : null
  target_tags             = length(var.spec.target_tags) > 0 ? var.spec.target_tags : null
  source_service_accounts = length(var.spec.source_service_accounts) > 0 ? var.spec.source_service_accounts : null
  target_service_accounts = length(var.spec.target_service_accounts) > 0 ? var.spec.target_service_accounts : null

  dynamic "log_config" {
    for_each = var.spec.log_config != null ? [var.spec.log_config] : []
    content {
      metadata = log_config.value.metadata
    }
  }

  # Create-time Resource Manager tag bindings, sent through the create-only
  # params block (fixed at create; see the lifecycle block below).
  dynamic "params" {
    for_each = length(var.spec.resource_manager_tags) > 0 ? [1] : []
    content {
      resource_manager_tags = var.spec.resource_manager_tags
    }
  }

  deletion_policy = var.spec.deletion_policy != "" ? var.spec.deletion_policy : null

  # params only steers the create: Google never returns it and a change
  # replaces the rule. So it is fixed at create, and an adoption plans no
  # change whatever the manifest says; tags on a rule that exists are bound
  # with a GcpTagBinding instead. Mirrored by IgnoreChanges in the Pulumi
  # module; the spec field comment tells manifest authors the same.
  lifecycle {
    ignore_changes = [params]
  }
}
