# Computed values shared across the module.

locals {
  # Resource-identity labels: the kuberneteslabelkeys set, identical to what
  # the Pulumi module stamps for the same manifest. User labels merge in
  # first so they can never override the identity keys.
  identity_labels_base = {
    "planton.dev/name" = var.metadata.name
    "planton.dev/kind" = "KubernetesIngress"
  }

  id_label = (
    var.metadata.id != null && try(var.metadata.id, "") != ""
  ) ? { "planton.dev/id" = var.metadata.id } : {}

  org_label = (
    var.metadata.org != null && try(var.metadata.org, "") != ""
  ) ? { "planton.dev/org" = var.metadata.org } : {}

  env_label = (
    var.metadata.env != null && try(var.metadata.env, "") != ""
  ) ? { "planton.dev/env" = var.metadata.env } : {}

  labels = merge(
    try(var.spec.labels, {}),
    local.identity_labels_base,
    local.id_label,
    local.org_label,
    local.env_label,
  )

  annotations = try(var.spec.annotations, {})

  # Fall back to the cluster's "default" namespace when the field arrives
  # null or empty — the same behavior as kubectl without a namespace flag.
  namespace = (
    try(var.spec.namespace, null) == null || try(var.spec.namespace, "") == ""
    ? "default"
    : var.spec.namespace
  )

  # Path types translate from proto enum names to the exact Kubernetes API
  # strings; an unset path_type defaults to Prefix — the portable semantics
  # every controller must implement identically.
  path_type_map = {
    "prefix"                  = "Prefix"
    "exact"                   = "Exact"
    "implementation_specific" = "ImplementationSpecific"
  }

  # The first host declared in the rules — the primary public FQDN this
  # Ingress serves, exported for downstream references.
  first_host = try([for r in var.spec.rules : r.host if r.host != ""][0], "")
}
