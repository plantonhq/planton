resource "kubernetes_namespace_v1" "jenkins_namespace" {
  count = var.spec.create_namespace ? 1 : 0

  metadata {
    name   = local.namespace
    labels = local.final_labels
  }
}

# The namespace was declared as the deprecated kubernetes_namespace before the
# provider's 3.x line; a state that holds it moves to the _v1 address in place.
moved {
  from = kubernetes_namespace.jenkins_namespace
  to   = kubernetes_namespace_v1.jenkins_namespace
}
