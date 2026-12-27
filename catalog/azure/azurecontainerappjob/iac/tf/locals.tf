locals {
  # Identity tags -- the same keys and values the Pulumi module writes.
  # planton_dev_kind is the CatalogKind enum name lowercased, spelled as
  # that exact literal; planton_dev_id is added (id_tag below) only when the
  # resource has an id, never with the name as a stand-in.
  base_tags = {
    "planton_dev_kind" = "azurecontainerappjob"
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

  # Probe transport wire values (Azure validates these case-sensitively).
  probe_transport_map = {
    "TCP_SOCKET" = "TCP"
    "HTTP_GET"   = "HTTP"
    "HTTPS_GET"  = "HTTPS"
  }

  # Volume storage-type wire values; absent deploys EmptyDir.
  volume_storage_type_map = {
    "EMPTY_DIR"      = "EmptyDir"
    "AZURE_FILE"     = "AzureFile"
    "NFS_AZURE_FILE" = "NfsAzureFile"
    "SECRET"         = "Secret"
  }

  # Managed-identity type wire values.
  identity_type_map = {
    "SYSTEM_ASSIGNED"          = "SystemAssigned"
    "USER_ASSIGNED"            = "UserAssigned"
    "SYSTEM_AND_USER_ASSIGNED" = "SystemAssigned, UserAssigned"
  }
}
