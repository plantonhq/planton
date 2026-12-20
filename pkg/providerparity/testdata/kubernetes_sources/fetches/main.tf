locals {
  version      = coalesce(var.spec.version, "v1.4.0")
  base_url     = "https://github.com/example/project/releases/download/${local.version}"
  manifest_url = "${local.base_url}/standard-install.yaml"
  crd_files    = ["a.yaml", "b.yaml"]
}

data "http" "manifest" {
  url = local.manifest_url
}

# The same URL again: Fetches holds it once.
data "http" "manifest_again" {
  url = local.manifest_url
}

data "http" "crds" {
  for_each = toset(local.crd_files)
  url      = "${local.base_url}/crds/${each.value}"
}

data "http" "indexed" {
  count = 1
  url   = "https://charts.example.com/${count.index}/index.yaml"
}

# A zero count fetches nothing.
data "http" "disabled" {
  count = 0
  url   = "https://never.example.com/index.yaml"
}

data "http" "token" {
  url = "https://registry.example.com/token"
}

# The URL reads another fetch's body: known only at apply.
data "http" "from_body" {
  url = jsondecode(data.http.token.response_body).next
}
