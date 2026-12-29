# The optional deployment namespace. Created before the CR; deleted with
# the resource (pre-existing-namespace deploys leave create_namespace
# false).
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
