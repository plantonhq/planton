locals {
  helm_chart_repo = "https://solr.apache.org/charts"
  helm_chart_name = "solr-operator"
  chart_version   = coalesce(try(var.spec.chart_version, null), "0.9.1")

  # yamlencode is not one of the census's functions: this local stays
  # unknown, and helm_crds_args still reads, because the chart's identity
  # does not depend on it.
  helm_release_values = [yamlencode({ installCRDs = false })]

  helm_crds_args = {
    install       = try(var.spec.crds.install, null) == null ? true : var.spec.crds.install
    version       = local.chart_version
    version_field = "spec.chart_version"
    chart = {
      repository      = local.helm_chart_repo
      name            = local.helm_chart_name
      values          = local.helm_release_values
      render_override = yamlencode({ crd = { create = true } })
    }
    bundle = null
  }
}

resource "helm_release" "solr_operator" {
  name       = "solr"
  repository = local.helm_chart_repo
  chart      = local.helm_chart_name
  version    = local.chart_version
  values     = local.helm_release_values
}
