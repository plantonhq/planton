locals {
  # Identity tags -- the same keys and values the Pulumi module writes.
  # planton_dev_kind is the CatalogKind enum name lowercased, spelled as
  # that exact literal; planton_dev_id is added (id_tag below) only when the
  # resource has an id, never with the name as a stand-in.
  base_tags = {
    "planton_dev_kind" = "azurecontainerappenvironment"
    "planton_dev_name" = var.metadata.name
  }

  org_tag = var.metadata.org != null ? { "planton_dev_org" = var.metadata.org } : {}
  env_tag = var.metadata.env != null ? { "planton_dev_env" = var.metadata.env } : {}

  id_tag = (
    var.metadata.id != null && var.metadata.id != ""
  ) ? { "planton_dev_id" = var.metadata.id } : {}

  # The user's spec tags first, then Planton's identity tags over them: the
  # identity keys always win, since Planton finds and attributes the
  # resource by them. Every other key (cost center, owner) is the user's.
  final_tags = merge(var.spec.tags, local.base_tags, local.org_tag, local.env_tag, local.id_tag)

  # Logging destination wire value. An explicit choice is honored as-is;
  # unset with a workspace deploys log-analytics (azurerm's own legacy
  # inference); unset without one omits the property (streaming-only).
  logs_destination_map = {
    "LOG_ANALYTICS" = "log-analytics"
    "AZURE_MONITOR" = "azure-monitor"
  }
  logs_destination = (
    var.spec.logs_destination != null
    ? local.logs_destination_map[var.spec.logs_destination]
    : (var.spec.log_analytics_workspace_id != null ? "log-analytics" : null)
  )

  # Public network access wire value; unset lets Azure derive it from
  # the network configuration.
  public_network_access_map = {
    "ENABLED"  = "Enabled"
    "DISABLED" = "Disabled"
  }
  public_network_access = (
    var.spec.public_network_access != null
    ? local.public_network_access_map[var.spec.public_network_access]
    : null
  )

  # Workload profile SKU wire spellings, spelled out row by row so a
  # vocabulary drift fails loudly at plan time instead of deploying a
  # wrong profile.
  workload_profile_type_map = {
    "CONSUMPTION"               = "Consumption"
    "CONSUMPTION_GPU_NC8AS_T4"  = "Consumption-GPU-NC8as-T4"
    "CONSUMPTION_GPU_NC24_A100" = "Consumption-GPU-NC24-A100"
    "D4"                        = "D4"
    "D8"                        = "D8"
    "D16"                       = "D16"
    "D32"                       = "D32"
    "E4"                        = "E4"
    "E8"                        = "E8"
    "E16"                       = "E16"
    "E32"                       = "E32"
    "NC24_A100"                 = "NC24-A100"
    "NC48_A100"                 = "NC48-A100"
    "NC96_A100"                 = "NC96-A100"
  }

  # Azure adds the standard Consumption profile to every environment and
  # reports it back, so it is sent beside the declared ones unless the spec
  # declares it: without it every plan would show a change.
  declares_consumption = anytrue([
    for profile in var.spec.workload_profiles :
    profile.workload_profile_type == "CONSUMPTION" || profile.name == "Consumption"
  ])
  workload_profiles = concat(var.spec.workload_profiles, local.declares_consumption ? [] : [{
    name                  = "Consumption"
    workload_profile_type = "CONSUMPTION"
    minimum_count         = null
    maximum_count         = null
  }])

  # Managed-identity type wire values.
  identity_type_map = {
    "SYSTEM_ASSIGNED"          = "SystemAssigned"
    "USER_ASSIGNED"            = "UserAssigned"
    "SYSTEM_AND_USER_ASSIGNED" = "SystemAssigned, UserAssigned"
  }
}
