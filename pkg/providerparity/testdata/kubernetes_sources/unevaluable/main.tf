data "http" "index" {
  url = "https://charts.example.com/index.json"
}

locals {
  repo          = "https://charts.example.com"
  chart_version = jsondecode(data.http.index.response_body).version
  pinned        = trimspace(file("${path.module}/VERSION"))
}

resource "helm_release" "from_data_source" {
  name       = "a"
  repository = local.repo
  chart      = "a"
  version    = local.chart_version
}

resource "helm_release" "from_unknown_function" {
  name       = "b"
  repository = local.repo
  chart      = "b"
  version    = local.pinned
}

resource "helm_release" "unpinned" {
  name       = "c"
  repository = local.repo
  chart      = "c"
}
