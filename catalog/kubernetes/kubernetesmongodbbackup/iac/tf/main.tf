# Applies one PerconaServerMongoDBBackup through kubectl_manifest
# (alekc/kubectl), applied server-side, named exactly as the resource: the
# name a KubernetesMongodbRestore references (the `backup_name` output).
#
# The operator takes a backup once and never re-reads its spec, so a changed
# spec replaces the object (replace_triggered_by on the spec tracker below):
# the old object is deleted first, its own finalizers deciding whether its
# data goes, then the new one takes a new backup under the same name. A change
# to the finalizers alone is applied in place, which is why the replacement
# is keyed on the spec and never on the whole yaml_body (force_new would
# delete the data of a backup whose delete finalizer is being turned off).
#
# No wait on the backup itself: its outcome is the object's status, and a
# KubernetesMongodbRestore that references it waits for it on its own. A
# destroy does wait (wait = true) until the operator has run the object's
# finalizers: it releases the backup lock on every backup and, with
# percona.com/delete-backup, deletes the data from storage. Pulumi
# equivalent: the module's ReplaceOnChanges("spec") with DeleteBeforeReplace.
resource "kubectl_manifest" "percona_server_mongo_db_backup" {
  yaml_body = yamlencode({
    apiVersion = "psmdb.percona.com/v1"
    kind       = "PerconaServerMongoDBBackup"
    metadata = merge(
      {
        name      = var.metadata.name
        namespace = var.spec.namespace
        labels    = local.labels
      },
      length(local.finalizers) > 0 ? { finalizers = local.finalizers } : {},
    )
    spec = local.manifest_spec
  })

  server_side_apply = true
  field_manager     = "planton"
  force_conflicts   = true
  wait              = true

  # BACKGROUND deletion, explicitly: with wait set the provider would default
  # to Foreground, whose own finalizer the garbage collector removes while the
  # operator runs percona.com/delete-backup. The operator then fails to save
  # the object after deleting the data, retries with no backup record left,
  # and on a keyless GCS storage never finishes. A backup has no children to
  # wait for. Pulumi twin: the pulumi.com/deletionPropagationPolicy annotation.
  delete_cascade = "Background"

  timeouts {
    delete = "30m"
  }

  lifecycle {
    replace_triggered_by = [terraform_data.spec_revision]
  }
}

# The spec the backup was taken with. It holds nothing in the cluster and is
# never imported: a change to the spec replaces it, and its replacement
# replaces the backup. On the first apply (or after an import) it is created
# and the backup is untouched.
resource "terraform_data" "spec_revision" {
  input = sha256(jsonencode(local.manifest_spec))
}
