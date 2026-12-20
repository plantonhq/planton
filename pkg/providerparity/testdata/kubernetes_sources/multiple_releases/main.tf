locals {
  helm_chart_repo = "https://blob.istio.io/istio-release/charts"
  version         = coalesce(var.spec.version, "1.30.3")
}

resource "helm_release" "base" {
  name       = "istio-base"
  repository = local.helm_chart_repo
  chart      = "base"
  version    = local.version
}

resource "helm_release" "istiod" {
  name       = "istiod"
  repository = local.helm_chart_repo
  chart      = "istiod"
  version    = local.version
}
