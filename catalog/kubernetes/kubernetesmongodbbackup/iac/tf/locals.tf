locals {
  # Planton identity labels — the planton.ai/* family defined once in
  # pkg/kubernetes/manifestprojection, which the Pulumi projection helper
  # stamps too. Conditional entries use the null-prune idiom: heterogeneous
  # conditional merges fail HCL type unification when sibling entries infer
  # as different object types.
  labels = {
    for k, v in {
      "planton.ai/resource"      = "true"
      "planton.ai/resource-name" = var.metadata.name
      "planton.ai/resource-kind" = "KubernetesMongodbBackup"
      "planton.ai/resource-id"   = (var.metadata.id != null && var.metadata.id != "") ? var.metadata.id : null
      "planton.ai/organization"  = (var.metadata.org != null && var.metadata.org != "") ? var.metadata.org : null
      "planton.ai/environment"   = (var.metadata.env != null && var.metadata.env != "") ? var.metadata.env : null
    } : k => v if v != null
  }

  # The object's finalizers (percona.com/delete-backup or none), written only
  # when the manifest lists one.
  finalizers = try(var.spec.finalizers, [])

  # The CR spec is var.spec minus the envelope: the namespace and the
  # finalizers map to the object's metadata instead. The converter already
  # emits camelCase, null-pruned keys with StringValueOrRef foreign keys
  # resolved to literal strings, so no other transformation is needed.
  manifest_spec = { for k, v in var.spec : k => v if !contains(["namespace", "finalizers"], k) }
}
