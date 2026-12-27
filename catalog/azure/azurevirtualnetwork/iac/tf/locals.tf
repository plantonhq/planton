locals {
  # Identity tags -- the same keys and values the Pulumi module writes.
  # planton_dev_kind is the CatalogKind enum name lowercased, spelled as
  # that exact literal; planton_dev_id is added (id_tag below) only when the
  # resource has an id, never with the name as a stand-in.
  base_tags = {
    "planton_dev_kind" = "azurevirtualnetwork"
    "planton_dev_name" = var.metadata.name
  }

  org_tag = (
    var.metadata.org != null && var.metadata.org != ""
  ) ? { "planton_dev_org" = var.metadata.org } : {}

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

  # Map the spec enum's name string to ARM's enforcement value. null keeps
  # the encryption block absent entirely (ARM's default: encryption off),
  # so an unspecified spec and Azure's default deploy identically on both
  # engines.
  encryption_enforcement = (
    var.spec.encryption == "ALLOW_UNENCRYPTED" ? "AllowUnencrypted" :
    var.spec.encryption == "DROP_UNENCRYPTED" ? "DropUnencrypted" : null
  )

  # Map the spec enum's name string to ARM's policy value. null lets
  # azurerm apply ARM's default ("Disabled"); only the opt-in "Basic" mode
  # is ever sent.
  private_endpoint_vnet_policies = (
    var.spec.private_endpoint_vnet_policies == "BASIC" ? "Basic" : null
  )
}
