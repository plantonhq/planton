output "restore_name" {
  description = "The PerconaServerMongoDBRestore object of this declaration (`<name>-<8 hex of the spec>`); its status.state is the run's outcome."
  value       = local.restore_name
}

output "namespace" {
  description = "Namespace of the run (the target cluster's)."
  value       = var.spec.namespace
}
