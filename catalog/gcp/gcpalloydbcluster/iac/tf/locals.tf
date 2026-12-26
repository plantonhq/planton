locals {
  project_id = var.spec.project_id != "" ? var.spec.project_id : null

  # User labels first so the platform's attribution labels win on key
  # conflicts — the catalog-wide merge order. Applied to the cluster AND
  # its bundled primary instance.
  labels = merge(
    var.spec.labels,
    {
      "planton_dev_name" = var.spec.cluster_name
      "planton_dev_kind" = "gcpalloydbcluster"
    },
    var.metadata.org != "" ? { "planton_dev_org" = var.metadata.org } : {},
    var.metadata.env != "" ? { "planton_dev_env" = var.metadata.env } : {},
    var.metadata.id != "" ? { "planton_dev_id" = var.metadata.id } : {},
  )
}
