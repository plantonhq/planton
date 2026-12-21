# The flagd Deployment, applied verbatim.
#
# Go renders the object, this module applies it. var.workload_object is the
# whole Deployment (apiVersion, kind, metadata, spec) in Kubernetes JSON, built
# by the one workload renderer (pkg/kubernetes/workload) that the Pulumi module
# uses too, so both engines apply the same object byte for byte: the flagd
# arguments, the ConfigMap sources mounted as directories (never subPath, which
# would never see an edit), the /healthz and /readyz probes on the management
# port (flagd reports ready only once every source has synced), and the
# sources checksum on the pod template that rolls the pods when a source
# changes. flagd reads its sources from FLAGD_SOURCES, out of the
# <name>-sources Secret this module writes (identity.tf).
#
# Server-side apply under the catalog's field manager, planton, as every
# catalog kubectl_manifest applies; force_conflicts takes the fields this module
# writes back from anyone who changed them by hand. The object never carries
# spec.replicas: the size has its own owner (kubectl_manifest.replicas below).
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
    kubernetes_namespace_v1.flagd,
    kubernetes_secret_v1.sources,
    kubernetes_secret_v1.env_secrets,
    kubectl_manifest.env_external_secret,
    terraform_data.env_secret_delivery,
    kubernetes_secret_v1.image_pull,
    kubernetes_service_account_v1.flagd,
    kubernetes_role_binding_v1.flag_reader,
  ]

  lifecycle {
    precondition {
      condition     = length(var.metadata.name) <= 63
      error_message = "metadata.name exceeds flagd's 63-character name budget (the Service is named after the resource, and a Service name is a 63-character DNS label)."
    }
    precondition {
      condition     = length(local.header_conflicts) == 0
      error_message = "A header is declared both plain and sensitive; declare it once."
    }
  }
}

# The size has its own owner.
#
# While the module owns the size (availability.replicas set, the HPA off), this
# second apply holds spec.replicas under its own field manager. Otherwise it
# does not exist, and the HPA, Kubernetes or an external autoscaler owns the
# live count. Pulumi twin: the
# workloadreplicas package.
#
# Why a separate manifest rather than replicas in the workload object:
#  - ignore_fields only hides drift; the provider still sends the field on
#    every apply, so the HPA's choice would be reset by each deploy.
#  - Leaving replicas out of the workload object (applied under the catalog's
#    field manager, planton, like every other catalog module) means the
#    workload apply never touches the size.
#  - apply_only makes removing this resource a no-op: nothing is sent and
#    nothing deleted, so when the HPA turns on it takes over the live count
#    where it stands instead of the field being released and reset to 1.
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
      replicas = local.replicas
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
