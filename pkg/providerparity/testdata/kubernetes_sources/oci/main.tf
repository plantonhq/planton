locals {
  helm_oci_repo   = "oci://ghcr.io/actions/actions-runner-controller-charts"
  helm_chart_name = "gha-runner-scale-set-controller"
  version         = "v0.14.2"
}

resource "helm_release" "controller" {
  name       = "c"
  repository = local.helm_oci_repo
  chart      = local.helm_chart_name
  version    = local.version
}

# A chart given as a full reference carries its own location.
resource "helm_release" "full_reference" {
  name    = "d"
  chart   = "oci://registry.example.com/charts/thing"
  version = "2.0.1"
}
