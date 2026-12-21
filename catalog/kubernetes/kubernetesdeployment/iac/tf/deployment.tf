# The apps/v1 Deployment, applied verbatim.
#
# Go renders the object, this module applies it. var.workload_object is the
# whole Deployment (apiVersion, kind, metadata, spec) in Kubernetes JSON, built
# by the one workload renderer (pkg/kubernetes/workload) that the Pulumi module
# uses too, so both engines apply the same object byte for byte. The renderer
# carries every PodSpec and Container field the spec can express in
# Kubernetes' own keys; re-spelling them here in a typed provider's blocks was
# where the engines drifted, and where fields the provider never modelled had
# to be refused.
#
# Server-side apply under the catalog's field manager, planton, as every
# catalog kubectl_manifest applies; force_conflicts takes the fields this module
# writes back from anyone who changed them by hand. The object never carries
# spec.replicas: the size has its own owner (kubectl_manifest.replicas below).
#
# Identity and exposure are composed, not created: pods run as the
# ServiceAccount named in spec.pod.service_account, and external exposure
# attaches through first-class ingress kinds referencing this workload's
# Service. This module never creates ServiceAccounts, RBAC objects,
# certificates, gateways, or routes.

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

# The size has its own owner.
#
# While the module owns the size (the spec declares replicas and the inline
# HPA is off), this second apply holds spec.replicas under its own field
# manager. Otherwise it does not exist, and the HPA, an external autoscaler or
# Kubernetes owns the live count. Pulumi twin: the workloadreplicas package.
#
# Why a separate manifest rather than replicas in the workload object:
#  - ignore_fields only hides drift; the provider still sends the field on
#    every apply, so an autoscaler's choice would be reset by each deploy.
#  - Leaving replicas out of the workload object (applied under the catalog's
#    field manager, planton, like every other catalog module) means the
#    workload apply never touches the size.
#  - apply_only makes removing this resource a no-op: nothing is sent and
#    nothing deleted, so when autoscaling turns on the HPA takes over the live
#    count where it stands instead of the field being released and reset to 1.
# It is replaced whenever the workload object is (a new uid), so a recreated
# Deployment is resized at once.
resource "kubectl_manifest" "replicas" {
  count = local.module_owns_size ? 1 : 0

  yaml_body = yamlencode({
    apiVersion = var.workload_object.apiVersion
    kind       = var.workload_object.kind
    metadata = {
      name      = var.workload_object.metadata.name
      namespace = var.workload_object.metadata.namespace
    }
    spec = {
      replicas = var.spec.availability.replicas
    }
  })
  field_manager     = "planton-replicas"
  server_side_apply = true
  force_conflicts   = true
  apply_only        = true

  depends_on = [kubectl_manifest.this]

  lifecycle {
    replace_triggered_by = [kubectl_manifest.this.uid]
  }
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

  depends_on = [kubectl_manifest.this, kubectl_manifest.replicas]

  lifecycle {
    replace_triggered_by = [kubectl_manifest.this]
  }
}
