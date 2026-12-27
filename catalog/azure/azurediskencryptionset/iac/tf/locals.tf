locals {
  # Identity tags -- the same keys and values the Pulumi module writes.
  # planton_dev_kind is the CatalogKind enum name lowercased, spelled as
  # that exact literal; planton_dev_id is added (id_tag below) only when the
  # resource has an id, never with the name as a stand-in.
  base_tags = {
    "planton_dev_kind" = "azurediskencryptionset"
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

  # Map the spec enums' name strings to ARM's values. null lets Azure apply
  # its default (EncryptionAtRestWithCustomerKey); only an explicit choice is
  # sent so an unspecified spec and Azure's default deploy identically on
  # both engines.
  encryption_type = (
    var.spec.encryption_type == "ENCRYPTION_AT_REST_WITH_CUSTOMER_KEY" ? "EncryptionAtRestWithCustomerKey" :
    var.spec.encryption_type == "ENCRYPTION_AT_REST_WITH_PLATFORM_AND_CUSTOMER_KEYS" ? "EncryptionAtRestWithPlatformAndCustomerKeys" :
    var.spec.encryption_type == "CONFIDENTIAL_VM_ENCRYPTED_WITH_CUSTOMER_KEY" ? "ConfidentialVmEncryptedWithCustomerKey" : null
  )

  identity_type = (
    var.spec.identity.type == "SYSTEM_ASSIGNED" ? "SystemAssigned" :
    var.spec.identity.type == "USER_ASSIGNED" ? "UserAssigned" :
    var.spec.identity.type == "SYSTEM_AND_USER_ASSIGNED" ? "SystemAssigned, UserAssigned" : null
  )
}
