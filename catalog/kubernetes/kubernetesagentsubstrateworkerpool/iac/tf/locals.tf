locals {
  # Planton identity labels — the planton.dev/* family defined once in
  # pkg/kubernetes/manifestprojection, which the Pulumi projection helper
  # stamps too. Conditional entries use the null-prune idiom: heterogeneous
  # conditional merges fail HCL type unification when sibling entries infer
  # as different object types.
  #
  # The object's own labels (var.spec.labels) sit under them: a key in both keeps
  # the identity value, so an object can never be relabelled as another resource.
  labels = merge(
    try(var.spec.labels, {}),
    {
      for k, v in {
        "planton.dev/name" = var.metadata.name
        "planton.dev/kind" = "KubernetesAgentSubstrateWorkerPool"
        "planton.dev/id"   = (var.metadata.id != null && var.metadata.id != "") ? var.metadata.id : null
        "planton.dev/org"  = (var.metadata.org != null && var.metadata.org != "") ? var.metadata.org : null
        "planton.dev/env"  = (var.metadata.env != null && var.metadata.env != "") ? var.metadata.env : null
      } : k => v if v != null
    },
  )

  # The object's own annotations, routed to metadata.annotations.
  annotations = try(var.spec.annotations, {})

  # The CR spec is var.spec minus the envelope: the fields that describe the
  # object (its namespace, its own labels and annotations) and map to its
  # metadata instead. The converter already emits camelCase, null-pruned keys
  # with StringValueOrRef foreign keys resolved to literal strings, so no other
  # transformation is needed.
  manifest_spec = { for k, v in var.spec : k => v if !contains(["namespace", "labels", "annotations"], k) }
}
