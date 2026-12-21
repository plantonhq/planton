# The batch/v1 Job, applied verbatim.
#
# Go renders the object, this module applies it. var.workload_object is the
# whole Job (apiVersion, kind, metadata, spec) in Kubernetes JSON, built by
# the one workload renderer (pkg/kubernetes/workload) that the Pulumi module
# uses too, so both engines apply the same object byte for byte. The renderer
# carries every PodSpec and Container field the spec can express in
# Kubernetes' own keys; re-spelling them here in a typed provider's blocks was
# where the engines drifted, and where fields the provider never modelled had
# to be refused.
#
# Server-side apply under the catalog's field manager, planton, as every
# catalog kubectl_manifest applies; force_conflicts takes the fields this module
# writes back from anyone who changed them by hand.
#
# A Job's pod template is immutable server-side (only parallelism, suspend and
# a few scheduling fields are mutable), so force_new replaces the Job on any
# change to the rendered object, deleting the old one and waiting for it to go
# before the new one is created. The apply does not wait for the Job to
# finish: whether it succeeds is the workload's own outcome, and blocking on
# completion would hang deploys of long batch runs.
#
# Identity is composed, not created: pods run as the ServiceAccount named in
# spec.pod.service_account. This module never creates ServiceAccounts, RBAC
# objects, certificates, gateways, or routes.

resource "kubectl_manifest" "this" {
  yaml_body         = yamlencode(var.workload_object)
  server_side_apply = true
  field_manager     = "planton"
  force_conflicts   = true
  force_new         = true
  wait              = true

  depends_on = [
    kubernetes_namespace_v1.this,
    kubernetes_secret_v1.env_secrets,
    kubernetes_secret_v1.image_pull,
    kubectl_manifest.env_external_secret,
    terraform_data.env_secret_delivery,
  ]
}
