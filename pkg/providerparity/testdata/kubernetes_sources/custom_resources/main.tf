locals {
  api_version = "kafka.strimzi.io/v1"
}

resource "kubectl_manifest" "topic" {
  yaml_body = yamlencode({
    apiVersion = local.api_version
    kind       = "KafkaTopic"
  })
}
