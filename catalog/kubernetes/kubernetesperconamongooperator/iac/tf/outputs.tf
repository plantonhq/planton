# Outputs — flattened onto KubernetesPerconaMongoOperatorOutputs
# by the platform. Keep in lockstep with the Pulumi module's exports.

output "namespace" {
  description = "Kubernetes namespace the operator was installed into"
  value       = local.namespace
}

output "release_name" {
  description = "Helm release name of the operator (metadata.name)"
  value       = local.release_name
}

output "service_account_name" {
  description = "Name of the operator's ServiceAccount (the chart's fullname), the subject a cloud identity binding names"
  value       = local.service_account_name
}
