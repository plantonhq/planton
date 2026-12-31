# Enable the Firestore API -- field settings are managed through the
# Firestore Admin API. disable_on_destroy stays false: resetting one field
# must never disable the API for everything else in the project.
resource "google_project_service" "firestore_api" {
  project = local.project_id
  service = "firestore.googleapis.com"

  disable_dependent_services = true
  disable_on_destroy         = false
}

# One field's settings in a Firestore collection group: its single-field
# indexes and its TTL policy. Firestore never creates or deletes a field: the
# provider's create and update both PATCH the field, and its destroy PATCHes
# the index and TTL configuration back to empty (the field returns to its
# inherited indexes and loses its TTL policy). Documents are never touched.
#
# The project, database, collection, field and TTL offset replace the
# resource. OpenTofu's default destroy-then-create order is the right one
# here and must stay: the replacement is the same Firestore field, so a
# create_before_destroy would write the new settings and then let the old
# resource's destroy reset them. (The Pulumi module sets
# DeleteBeforeReplace for the same reason.)
resource "google_firestore_field" "this" {
  project    = local.project_id
  database   = local.database
  collection = var.spec.collection
  field      = var.spec.field

  # Declared index_config: the field's indexes become exactly what it lists.
  # exempt (the manifest's word, dropped before this module runs) arrives as
  # an index_config with no indexes, which is the provider's and the API's
  # spelling of "no single-field indexes". Unset: the block is omitted and
  # the field keeps its inherited indexes.
  dynamic "index_config" {
    for_each = var.spec.index_config != null ? [var.spec.index_config] : []
    content {
      dynamic "indexes" {
        for_each = index_config.value.indexes
        content {
          order        = indexes.value.order != "" ? indexes.value.order : null
          array_config = indexes.value.array_config != "" ? indexes.value.array_config : null
          # Null leaves the provider's default, COLLECTION.
          query_scope = indexes.value.query_scope != "" ? indexes.value.query_scope : null
        }
      }
    }
  }

  # The block's presence is what turns TTL on at the provider; an absent
  # block turns an existing policy off.
  dynamic "ttl_config" {
    for_each = local.ttl_enabled ? [var.spec.ttl_config] : []
    content {
      # Optional and computed at the provider: null keeps whatever offset
      # the field already carries, so it is sent only when set.
      expiration_offset = ttl_config.value.expiration_offset != "" ? ttl_config.value.expiration_offset : null
    }
  }

  # Client-side: return once Google accepts the PATCH instead of waiting for
  # the operation that applies it. False is the provider default -- send
  # null instead so plans stay clean.
  skip_wait = var.spec.skip_wait ? true : null

  # Destroy-time guard: PREVENT fails the destroy; ABANDON unmanages the
  # field and leaves its settings live. Null falls back to the provider
  # default (DELETE, which resets the settings).
  deletion_policy = var.spec.deletion_policy != "" ? var.spec.deletion_policy : null

  depends_on = [google_project_service.firestore_api]
}
