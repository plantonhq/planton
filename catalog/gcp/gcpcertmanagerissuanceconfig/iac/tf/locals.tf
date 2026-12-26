locals {
  # An empty project_id falls back to the provider's default project.
  project_id = var.spec.project_id != "" ? var.spec.project_id : null

  # issuance_config_name falls back to metadata.name -- explicit conditional, so
  # both engines derive the identical cloud-side name.
  issuance_config_name = var.spec.issuance_config_name != "" ? var.spec.issuance_config_name : var.metadata.name

  # Empty defers to the provider default ("global"); the output reports the
  # effective location either way.
  location = var.spec.location != "" ? var.spec.location : null

  base_labels = {
    "planton_dev_name" = local.issuance_config_name
    "planton_dev_kind" = "gcpcertmanagerissuanceconfig"
  }

  org_label = (
    var.metadata.org != null && var.metadata.org != ""
  ) ? { "planton_dev_org" = var.metadata.org } : {}

  env_label = (
    var.metadata.env != null && var.metadata.env != ""
  ) ? { "planton_dev_env" = var.metadata.env } : {}

  id_label = (
    var.metadata.id != null && var.metadata.id != ""
  ) ? { "planton_dev_id" = var.metadata.id } : {}

  # User labels first so platform attribution labels win on key conflicts --
  # identical merge order to the Pulumi module.
  final_labels = merge(
    var.spec.labels,
    local.base_labels,
    local.org_label,
    local.env_label,
    local.id_label,
  )
}
