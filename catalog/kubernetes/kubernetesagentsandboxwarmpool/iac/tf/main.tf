# Applies the SandboxWarmPool custom resource through kubectl_manifest (alekc/kubectl):
# no plan-time cluster dependency (plannable before the CRDs exist), applied
# server-side under the catalog's field manager, planton. No wait,
# deliberately: the CR is configuration its controller consumes; applying it
# server-side-validated is the whole contract. Pulumi equivalent: the typed
# CR without await annotations.
resource "kubectl_manifest" "sandbox_warm_pool" {
  yaml_body = yamlencode({
    apiVersion = "extensions.agents.x-k8s.io/v1beta1"
    kind       = "SandboxWarmPool"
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
