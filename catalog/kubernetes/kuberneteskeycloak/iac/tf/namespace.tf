# The optional namespace. Created before the CR (the CR and every
# operator-created child is namespaced); deleted with the resource.
# Pre-existing-namespace deployments leave create_namespace false.
#
# NOTE the operator watch contract: with the default namespaced watch,
# the KubernetesKeycloakOperator and its Keycloak declarations live in
# the SAME namespace — a freshly created namespace needs an operator
# watching it before the CR reconciles.
resource "kubernetes_namespace_v1" "namespace" {
  count = try(var.spec.create_namespace, false) ? 1 : 0

  metadata {
    name   = local.namespace
    labels = local.labels
  }

  # A namespace is gone only once every finalizer in it is released; some
  # clusters release theirs on their own schedule (GKE frees a Gateway-routed
  # service's network endpoint group about 25 minutes after the delete).
  timeouts {
    delete = "45m"
  }
}
