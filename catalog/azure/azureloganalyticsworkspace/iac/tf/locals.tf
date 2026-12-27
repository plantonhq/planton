locals {
  # Identity tags -- the same keys and values the Pulumi module writes.
  # planton_dev_kind is the CatalogKind enum name lowercased, spelled as
  # that exact literal; planton_dev_id is added (id_tag below) only when the
  # resource has an id, never with the name as a stand-in.
  base_tags = {
    "planton_dev_kind" = "azureloganalyticsworkspace"
    "planton_dev_name" = var.metadata.name
  }

  # Organization tag only if var.metadata.org is non-empty
  org_tag = (
    var.metadata.org != null && var.metadata.org != ""
  ) ? { "planton_dev_org" = var.metadata.org } : {}

  # Environment tag only if var.metadata.env is non-empty
  env_tag = (
    var.metadata.env != null && var.metadata.env != ""
  ) ? { "planton_dev_env" = var.metadata.env } : {}

  id_tag = (
    var.metadata.id != null && var.metadata.id != ""
  ) ? { "planton_dev_id" = var.metadata.id } : {}

  # The user's spec tags first, then Planton's identity tags over them: the
  # identity keys always win, since Planton finds and attributes the
  # resource by them. Every other key (cost center, owner) is the user's.
  final_tags = merge(var.spec.tags, local.base_tags, local.org_tag, local.env_tag, local.id_tag)

  # SKU wire values. The tfvars wire format carries the FULL proto enum
  # value name; an absent sku deploys Azure's recommended PerGB2018.
  # Standard/Premium/LACluster/Unlimited are deliberately not mapped:
  # Azure blocks creating workspaces on them (see the spec enum comment).
  sku_map = {
    "PER_GB_2018"          = "PerGB2018"
    "CAPACITY_RESERVATION" = "CapacityReservation"
    "PER_NODE"             = "PerNode"
    "STANDALONE"           = "Standalone"
  }
  sku = (
    var.spec.sku != null && var.spec.sku != ""
    ? local.sku_map[var.spec.sku]
    : "PerGB2018"
  )

  # Identity type wire values. Workspaces accept exactly SystemAssigned or
  # UserAssigned -- the combined model does not exist on this resource.
  identity_type_map = {
    "SYSTEM_ASSIGNED" = "SystemAssigned"
    "USER_ASSIGNED"   = "UserAssigned"
  }
}
