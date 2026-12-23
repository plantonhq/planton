# The version has one owner. A version in the spec is the spec's: it is sent as
# written, and changing it upgrades the deployment in place. Without one, Azure
# owns the version, but azurerm can't say so: its schema makes the field
# optional and not computed, so a create records it as empty whatever Azure
# picked, and a later plan proposes to clear the version it reads back. So the
# module always names Azure's version itself: the one that is running, or, before
# the first deploy, the model's current default, which is what Azure would pick.
# The plan then says which version will deploy, and nothing is left to change or
# to report as drift after it. Delete the reads once azurerm marks the version
# computed (hashicorp/terraform-provider-azurerm#33537).
data "azapi_resource" "running" {
  count = var.spec.model.version == "" ? 1 : 0

  # The API version azurerm itself uses for deployments.
  type      = "Microsoft.CognitiveServices/accounts/deployments@2026-03-01"
  parent_id = var.spec.cognitive_account_id
  name      = var.spec.name

  # Nothing is running yet on the first deploy, nor on a destroy after the
  # account is gone.
  ignore_not_found       = true
  response_export_values = ["properties.model.version"]
}

# The models are listed only before a first deploy. The account is read first
# because listing the models of an account that is gone fails, which would stop
# a destroy that has nothing left to delete.
data "azapi_resource" "account" {
  count = var.spec.model.version == "" && local.running_version == null ? 1 : 0

  type                   = "Microsoft.CognitiveServices/accounts@2026-03-01"
  resource_id            = var.spec.cognitive_account_id
  ignore_not_found       = true
  response_export_values = []
}

data "azapi_resource_list" "models" {
  count = try(data.azapi_resource.account[0].exists, false) ? 1 : 0

  type                   = "Microsoft.CognitiveServices/accounts/models@2026-03-01"
  parent_id              = var.spec.cognitive_account_id
  response_export_values = ["value"]
}

# Create the model deployment on its Azure AI services account --
# which actual model applications call through the account's endpoint
# (the deployment's NAME is the model parameter they pass). The
# pay-per-token SKUs (Standard/GlobalStandard/DataZone*) carry no idle
# cost -- capacity is a rate limit in thousands of tokens-per-minute;
# the ProvisionedManaged SKUs bill their PTU capacity continuously
# while the deployment exists.
#
# Which models exist at which capacities differs per region and per
# subscription quota -- ARM rejects what the region or quota cannot
# host, so quota errors surface here, never as silent degradation.
resource "azurerm_cognitive_deployment" "main" {
  name = var.spec.name

  # The parent account (kind "OpenAI" or "AIServices"). ForceNew.
  cognitive_account_id = var.spec.cognitive_account_id

  dynamic_throttling_enabled = var.spec.dynamic_throttling_enabled

  # Format and name are ForceNew -- a different model is a new
  # deployment; version updates in place.
  model {
    format  = var.spec.model.format
    name    = var.spec.model.name
    version = var.spec.model.version != "" ? var.spec.model.version : local.azure_version
  }

  sku {
    # Already a wire value in the spec.
    name = var.spec.sku.name
    # Enum name -> wire value; unspecified ("") omits the property so
    # ARM derives the tier from the SKU name.
    tier   = lookup(local.sku_tier_wire, var.spec.sku.tier, null)
    size   = var.spec.sku.size != "" ? var.spec.sku.size : null
    family = var.spec.sku.family != "" ? var.spec.sku.family : null
    # Unset applies the provider default of 1. The in-place scale knob.
    capacity = var.spec.sku.capacity
  }

  # Optional+Computed on the provider: emit null when the spec leaves
  # it empty so ARM assigns its default policy and reads don't drift.
  rai_policy_name = var.spec.rai_policy_name != "" ? var.spec.rai_policy_name : null

  # Enum name -> wire value; unspecified ("") lets the provider apply
  # its default, "OnceNewDefaultVersionAvailable".
  version_upgrade_option = lookup(local.version_upgrade_option_wire, var.spec.version_upgrade_option, null)
}
