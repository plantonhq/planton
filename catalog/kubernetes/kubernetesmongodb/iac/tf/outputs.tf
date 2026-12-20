# Outputs: the same names and derivations as the Pulumi module's Connection
# (KubernetesMongodbOutputs).

output "namespace" {
  description = "Namespace the cluster runs in"
  value       = local.namespace
}

output "cluster_name" {
  description = "Name of the PerconaServerMongoDB resource (equals metadata.name); every object the operator creates is named after it"
  value       = local.cluster_name
}

output "service" {
  description = "The Service applications connect to: `<name>-mongos` when sharded, otherwise the first replica set's Service (`<name>-<rs>`)"
  value       = local.service_name
}

output "kube_endpoint" {
  description = "In-cluster connection endpoint (`<service>.<namespace>.<dns suffix>:<port>`)"
  value       = local.kube_endpoint
}

output "replica_set" {
  description = "The first replica set's name (the driver's replicaSet parameter); empty for a sharded cluster"
  value       = local.replica_set
}

output "port_forward_command" {
  description = "Port-forward command for reaching the database from a workstation"
  value       = "kubectl port-forward svc/${local.service_name} -n ${local.namespace} 27017:${local.port}"
}

output "admin_password_secret" {
  description = "Secret key holding the database-admin password (paired username key: MONGODB_DATABASE_ADMIN_USER)"
  value = {
    name = local.users_secret_name
    key  = "MONGODB_DATABASE_ADMIN_PASSWORD"
  }
}

output "connection_uri" {
  description = "The cluster's connection string, with no credentials"
  value       = local.connection_uri
}
