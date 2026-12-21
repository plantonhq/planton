# The optional HorizontalPodAutoscaler and PodDisruptionBudget (Pulumi twin:
# scaling.go).
resource "kubernetes_horizontal_pod_autoscaler_v2" "flagd" {
  count = local.hpa_enabled ? 1 : 0
  metadata {
    name      = local.name
    namespace = local.namespace
    labels    = local.labels
  }
  spec {
    min_replicas = local.replicas
    max_replicas = var.spec.availability.horizontal_pod_autoscaling.max_replicas
    scale_target_ref {
      api_version = "apps/v1"
      kind        = "Deployment"
      name        = local.name
    }
    dynamic "metric" {
      for_each = try(var.spec.availability.horizontal_pod_autoscaling.target_cpu_utilization_percent, null) != null ? [var.spec.availability.horizontal_pod_autoscaling.target_cpu_utilization_percent] : []
      content {
        type = "Resource"
        resource {
          name = "cpu"
          target {
            type                = "Utilization"
            average_utilization = metric.value
          }
        }
      }
    }
    dynamic "metric" {
      for_each = try(var.spec.availability.horizontal_pod_autoscaling.target_memory_utilization, "") != "" ? [var.spec.availability.horizontal_pod_autoscaling.target_memory_utilization] : []
      content {
        type = "Resource"
        resource {
          name = "memory"
          target {
            type          = "AverageValue"
            average_value = metric.value
          }
        }
      }
    }
  }
  depends_on = [kubectl_manifest.this]
}

resource "kubernetes_pod_disruption_budget_v1" "flagd" {
  count = try(var.spec.availability.pod_disruption_budget.enabled, false) == true ? 1 : 0
  metadata {
    name      = local.name
    namespace = local.namespace
    labels    = local.labels
  }
  spec {
    max_unavailable = try(var.spec.availability.pod_disruption_budget.max_unavailable, "") != "" ? var.spec.availability.pod_disruption_budget.max_unavailable : null
    min_available   = try(var.spec.availability.pod_disruption_budget.max_unavailable, "") != "" ? null : (try(var.spec.availability.pod_disruption_budget.min_available, "") != "" ? var.spec.availability.pod_disruption_budget.min_available : "1")
    selector {
      match_labels = local.selector_labels
    }
  }
  depends_on = [kubectl_manifest.this]
}
