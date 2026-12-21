# The apps/v1 DaemonSet, applied verbatim.
#
# Go renders the object, this module applies it. var.workload_object is the
# whole DaemonSet (apiVersion, kind, metadata, spec) in Kubernetes JSON, built by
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
# A DaemonSet has no replica count: node membership is the count.
#
# Identity and permissions are composed, not created: pods run as the
# ServiceAccount named in spec.pod.service_account. This module never creates
# ServiceAccounts, RBAC objects, certificates, gateways, or routes.

resource "kubectl_manifest" "this" {
  yaml_body         = yamlencode(var.workload_object)
  server_side_apply = true
  field_manager     = "planton"
  force_conflicts   = true

  # The provider waits for a rollout by default; the wait lives on
  # kubectl_manifest.rollout instead, so this apply always records the
  # workload in state, even when its first rollout fails.
  wait_for_rollout = false


  depends_on = [
    kubernetes_namespace_v1.this,
    kubernetes_secret_v1.env_secrets,
    kubernetes_secret_v1.image_pull,
    kubectl_manifest.env_external_secret,
    terraform_data.env_secret_delivery,
  ]
}

# The rollout wait has its own resource.
#
# Every change to the workload re-runs this apply, which sends only the
# object's identity under its own field manager (so it owns no field and
# changes nothing) and then waits for the rollout the change started; it
# fails when the new pods never become ready. The wait is kept off the
# workload apply because a kubectl_manifest whose create fails while it waits
# is not written to state: the workload would then exist in the cluster but
# not in state, and a destroy after a failed first rollout would leave it
# behind. Here the workload is always in state, and a failed wait leaves only
# this resource unrecorded, so the next apply waits again. apply_only: its
# removal sends nothing.
resource "kubectl_manifest" "rollout" {
  yaml_body = yamlencode({
    apiVersion = var.workload_object.apiVersion
    kind       = var.workload_object.kind
    metadata = {
      name      = var.workload_object.metadata.name
      namespace = var.workload_object.metadata.namespace
    }
  })
  field_manager     = "planton-rollout"
  server_side_apply = true
  apply_only        = true
  wait_for_rollout  = true

  depends_on = [kubectl_manifest.this]

  lifecycle {
    replace_triggered_by = [kubectl_manifest.this]
  }
}
