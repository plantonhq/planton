# The resource's id is the Azure Resource Manager ID, the one role
# assignments (Storage Table Data Reader/Contributor) scope to. The
# resource_manager_id attribute is declared by this provider line but never
# set, so it is not used here.
output "table_id" {
  description = "The Azure Resource Manager ID of the table"
  value       = azurerm_storage_table.main.id
}

output "table_name" {
  description = "The name of the table"
  value       = azurerm_storage_table.main.name
}

# Parsed from the account ARM ID -- consumers frequently need the
# account/table name pair (SDK clients, Functions table bindings).
output "storage_account_name" {
  description = "The name of the storage account the table lives in"
  value       = local.storage_account_name
}
