# Local values and computed configuration

locals {
  # Planton's identity labels laid over the spec's own labels: a key in both
  # keeps the identity value, the same merge the Pulumi module makes.
  labels = merge(
    try(var.spec.labels,
      {
        "planton.dev/name" = var.metadata.name
        "planton.dev/kind" = "KubernetesConfigMap"
      },
      var.metadata.id != null && var.metadata.id != "" ? { "planton.dev/id" = var.metadata.id } : {},
      var.metadata.org != null && var.metadata.org != "" ? { "planton.dev/org" = var.metadata.org } : {},
      var.metadata.env != null && var.metadata.env != "" ? { "planton.dev/env" = var.metadata.env } : {},
    {}),
  )

  # Build annotations
  annotations = try(var.spec.annotations, {})

  # Fall back to the cluster's "default" namespace when the field arrives
  # null or empty — the same behavior as kubectl without a namespace flag.
  namespace = (
    try(var.spec.namespace, null) == null || try(var.spec.namespace, "") == ""
    ? "default"
    : var.spec.namespace
  )

  # UTF-8 entries pass through as-is; binary entries are already
  # base64-encoded strings (the wire form Kubernetes stores for binaryData)
  # and also pass through unchanged.
  data        = try(var.spec.data, {})
  binary_data = try(var.spec.binary_data, {})
}
