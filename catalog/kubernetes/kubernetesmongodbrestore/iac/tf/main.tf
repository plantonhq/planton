# Applies one PerconaServerMongoDBRestore run through kubectl_manifest
# (alekc/kubectl), applied server-side, named per declaration
# (local.restore_name): a changed spec replaces the object, which is a new run.
#
# No wait on the run: its outcome is the object's status, and a large restore
# outlasts any apply. The run starts only against a ready cluster, because the
# KubernetesMongodb apply waits for ready. Pulumi equivalent: the module's
# Object, which names the run the same way.
resource "kubectl_manifest" "percona_server_mongo_db_restore" {
  yaml_body = yamlencode({
    apiVersion = "psmdb.percona.com/v1"
    kind       = "PerconaServerMongoDBRestore"
    metadata = {
      name      = local.restore_name
      namespace = var.spec.namespace
      labels    = local.labels
    }
    spec = local.manifest_spec
  })

  server_side_apply = true
  field_manager     = "planton"
  force_conflicts   = true
}
