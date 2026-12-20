locals {
  default_chart_version = "1.0.0"
  # The proto default (the spec value the test passes) wins over the module's.
  chart_version = try(var.spec.chart_version, "") != "" ? var.spec.chart_version : local.default_chart_version
}

resource "helm_release" "from_proto_default" {
  name       = "a"
  repository = "https://charts.example.com"
  chart      = "proto-default"
  version    = local.chart_version
}

# The variable's optional() default applies to a null field, as in Terraform.
resource "helm_release" "from_variable_default" {
  name       = "b"
  repository = "https://charts.example.com"
  chart      = "variable-default"
  version    = var.spec.app_version
}
