# A module that applies built-in workload objects itself: one Deployment, and
# two Jobs (so they are keyed by label), beside a Service that is not a
# workload object.
resource "kubernetes_deployment_v1" "this" {
  metadata {
    name = var.metadata.name
  }
}

resource "kubernetes_job_v1" "migrate" {
  metadata {
    name = "${var.metadata.name}-migrate"
  }
}

resource "kubernetes_job_v1" "seed" {
  metadata {
    name = "${var.metadata.name}-seed"
  }
}

resource "kubernetes_service_v1" "this" {
  metadata {
    name = var.metadata.name
  }
}
