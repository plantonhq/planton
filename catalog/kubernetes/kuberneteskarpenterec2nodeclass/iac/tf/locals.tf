locals {
  # Planton identity labels — the planton.dev/* family defined once in
  # pkg/kubernetes/manifestprojection, which the Pulumi projection helper
  # stamps too. Conditional entries use the null-prune idiom: heterogeneous
  # conditional merges fail HCL type unification when sibling entries infer
  # as different object types.
  labels = {
    for k, v in {
      "planton.dev/name" = var.metadata.name
      "planton.dev/kind" = "KubernetesKarpenterEc2NodeClass"
      "planton.dev/id"   = (var.metadata.id != null && var.metadata.id != "") ? var.metadata.id : null
      "planton.dev/org"  = (var.metadata.org != null && var.metadata.org != "") ? var.metadata.org : null
      "planton.dev/env"  = (var.metadata.env != null && var.metadata.env != "") ? var.metadata.env : null
    } : k => v if v != null
  }

  # Cluster-scoped CR: the converter already emits camelCase, null-pruned keys,
  # so the spec is passed through unchanged.
  manifest_spec = var.spec
}
