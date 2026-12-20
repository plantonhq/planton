resource "kubernetes_config_map_v1" "this" {
  metadata {
    name = var.metadata.name
  }
}
