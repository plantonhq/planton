locals {
  release             = "v1.0.1"
  bundle_name         = "substrate"
  upstream_files_base = "https://raw.githubusercontent.com/example/substrate/"
  crd_files           = ["crds/workerpools.yaml", "crds/sandboxconfigs.yaml"]

  helm_crds_args = {
    version = coalesce(try(var.spec.version, null), local.release)
    chart   = null
    bundle = {
      name = local.bundle_name
      urls = concat(
        [for path in local.crd_files : "${local.upstream_files_base}{{version}}/${path}"],
        ["https://example.com/static/crds.yaml"],
      )
    }
  }
}
