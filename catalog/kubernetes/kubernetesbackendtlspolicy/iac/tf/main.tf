# Applies the BackendTLSPolicy custom resource through kubectl_manifest (alekc/kubectl):
# no plan-time cluster dependency (plannable before the CRDs exist), applied
# server-side under the catalog's field manager, planton. No wait,
# deliberately: the CR is configuration its controller consumes; applying it
# server-side-validated is the whole contract. Pulumi equivalent: the typed
# CR without await annotations.
resource "kubectl_manifest" "backend_tls_policy" {
  yaml_body = yamlencode({
    apiVersion = "gateway.networking.k8s.io/v1"
    kind       = "BackendTLSPolicy"
    metadata = {
      name      = var.metadata.name
      namespace = var.spec.namespace
      labels    = local.labels
    }
    spec = local.manifest_spec
  })

  server_side_apply = true
  field_manager     = "planton"
  force_conflicts   = true
}
