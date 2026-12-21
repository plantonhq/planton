output "backup_name" {
  description = "The PerconaServerMongoDBBackup object, named as the resource: what a KubernetesMongodbRestore's backupName references. Its status carries the state, the destination and any error."
  value       = var.metadata.name
}

output "namespace" {
  description = "Namespace of the backup (its cluster's)."
  value       = var.spec.namespace
}
