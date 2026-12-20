locals {
  chart_version = lower("1.15.0")
}

resource "helm_release" "flink_operator" {
  name       = "flink"
  repository = "https://downloads.apache.org/flink/flink-kubernetes-operator-${local.chart_version}/"
  chart      = "flink-kubernetes-operator"
  version    = local.chart_version
}
