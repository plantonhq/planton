output "namespace" {
  description = "Namespace of the created PerconaServerMongoDBClusterSync."
  value       = var.spec.namespace
}

output "cluster_sync_name" {
  description = "Name of the created PerconaServerMongoDBClusterSync (equals metadata.name)."
  value       = var.metadata.name
}
