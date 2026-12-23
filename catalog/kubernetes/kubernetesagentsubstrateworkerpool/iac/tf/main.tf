# Applies the WorkerPool custom resource through kubectl_manifest (alekc/kubectl):
# no plan-time cluster dependency (plannable before the CRDs exist), applied
# server-side under the catalog's field manager, planton. No wait,
# deliberately: the CR is configuration its controller consumes; applying it
# server-side-validated is the whole contract. Pulumi equivalent: the typed
# CR without await annotations.
resource "kubectl_manifest" "worker_pool" {
  yaml_body = yamlencode({
    apiVersion = "ate.dev/v1"
    kind       = "WorkerPool"
    metadata = {
      name        = var.metadata.name
      namespace   = var.spec.namespace
      labels      = local.labels
      annotations = local.annotations
    }
    spec = local.manifest_spec
  })

  server_side_apply = true
  field_manager     = "planton"
  force_conflicts   = true
}
