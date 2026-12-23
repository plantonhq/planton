# Applies the PerconaServerMongoDB custom resource through kubectl_manifest
# (alekc/kubectl): no plan-time cluster dependency (plannable before the
# operator's definitions exist, so an infra chart deploys the operator and its
# databases in one run), applied server-side.
#
# The apply waits for status.state == ready, so whatever is composed on the
# cluster (a KubernetesMongodbRestore, a KubernetesMongodbClusterSync, an
# application) starts against a database that takes connections: a Restore
# applied to a cluster still starting is parked for good in "get backup meta:
# not found". Three members on an autoscaled cluster take minutes each, hence
# the 30-minute timeout. A paused or unmanaged cluster never reports ready and
# is not waited on. Pulumi equivalent: the pulumi.com/waitFor annotation the
# module's Object adds.
resource "kubectl_manifest" "mongodb" {
  yaml_body = yamlencode({
    apiVersion = "psmdb.percona.com/v1"
    kind       = "PerconaServerMongoDB"
    metadata = {
      name       = local.cluster_name
      namespace  = local.namespace
      labels     = local.labels
      finalizers = local.finalizers
    }
    spec = local.manifest_spec
  })

  server_side_apply = true
  field_manager     = "planton"
  force_conflicts   = true

  dynamic "wait_for" {
    for_each = local.awaits_ready ? [1] : []
    content {
      field {
        key   = "status.state"
        value = "ready"
      }
    }
  }

  timeouts {
    create = "30m"
  }
}
