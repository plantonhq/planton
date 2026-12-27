locals {
  # Identity tags -- the same keys and values the Pulumi module writes.
  # planton_dev_kind is the CatalogKind enum name lowercased, spelled as
  # that exact literal; planton_dev_id is added (id_tag below) only when the
  # resource has an id, never with the name as a stand-in.
  base_tags = {
    "planton_dev_kind" = "azuremonitormetricalert"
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

  # Enum wire maps. The tfvars wire format carries the FULL proto enum
  # value names -- these maps must match them verbatim.
  aggregation_map = {
    "AVERAGE" = "Average"
    "COUNT"   = "Count"
    "MINIMUM" = "Minimum"
    "MAXIMUM" = "Maximum"
    "TOTAL"   = "Total"
  }

  # One shared operator vocabulary speaks both criteria families' wire
  # dialects (the spec CELs keep each family to its legal subset).
  operator_map = {
    "EQUALS"                = "Equals"
    "GREATER_THAN"          = "GreaterThan"
    "GREATER_THAN_OR_EQUAL" = "GreaterThanOrEqual"
    "LESS_THAN"             = "LessThan"
    "LESS_THAN_OR_EQUAL"    = "LessThanOrEqual"
    "GREATER_OR_LESS_THAN"  = "GreaterOrLessThan"
  }

  dimension_operator_map = {
    "INCLUDE"     = "Include"
    "EXCLUDE"     = "Exclude"
    "STARTS_WITH" = "StartsWith"
  }

  sensitivity_map = {
    "LOW"    = "Low"
    "MEDIUM" = "Medium"
    "HIGH"   = "High"
  }
}
