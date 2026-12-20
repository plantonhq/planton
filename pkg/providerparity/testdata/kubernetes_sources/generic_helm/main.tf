locals {
  helm_chart_repo = var.spec.repo
  helm_chart_name = var.spec.chart
  chart_version   = var.spec.version

  helm_crds_args = {
    version = local.chart_version
    chart = {
      repository = local.helm_chart_repo
      name       = local.helm_chart_name
    }
    bundle = null
  }
}

resource "helm_release" "helm_release" {
  name       = "r"
  repository = var.spec.repo
  chart      = var.spec.chart
  version    = var.spec.version
}
