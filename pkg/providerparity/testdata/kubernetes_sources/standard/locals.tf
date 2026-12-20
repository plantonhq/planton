locals {
  helm_chart_repo = "https://open-telemetry.github.io/opentelemetry-helm-charts/"
  helm_chart_name = "opentelemetry-operator"
  chart_version   = coalesce(try(var.spec.chart_version, null), "0.120.0")
  release_name    = var.metadata.name
}
