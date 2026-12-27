locals {
  # Honor the spec contract: an empty project_id falls back to the provider's
  # default project (ambient credentials decide).
  project_id = var.spec.project_id != "" ? var.spec.project_id : null

  base_labels = {
    "planton_dev_name" = var.metadata.name
    "planton_dev_kind" = "gcpdnszone"
  }

  id_label = (
    var.metadata.id != null && var.metadata.id != ""
  ) ? { "planton_dev_id" = var.metadata.id } : {}

  org_label = (
    var.metadata.org != null && var.metadata.org != ""
  ) ? { "planton_dev_org" = var.metadata.org } : {}

  env_label = (
    var.metadata.env != null && var.metadata.env != ""
  ) ? { "planton_dev_env" = var.metadata.env } : {}

  # The user's spec labels first, then Planton's identity labels over them:
  # the identity keys always win, since Planton finds and attributes the zone
  # by them.
  platform_labels = merge(local.base_labels, local.id_label, local.org_label, local.env_label)
  labels          = merge(var.spec.labels, local.platform_labels)

  managed_zone_name = replace(var.metadata.name, ".", "-")

  # When dns_name is omitted, derive from metadata.name (legacy behavior).
  zone_dns_name = var.spec.dns_name != "" ? var.spec.dns_name : "${var.metadata.name}."

  description = var.spec.description != "" ? var.spec.description : "managed-zone for ${var.metadata.name}"

  visibility = coalesce(var.spec.visibility, "public")
}
