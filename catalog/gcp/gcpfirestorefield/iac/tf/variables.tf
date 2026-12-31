variable "metadata" {
  description = "Catalog object metadata"
  type = object({
    name        = string
    id          = optional(string, "")
    org         = optional(string, "")
    env         = optional(string, "")
    labels      = optional(map(string), {})
    annotations = optional(map(string), {})
    tags        = optional(list(string), [])
  })
}

variable "spec" {
  description = "GcpFirestoreField specification"
  type = object({
    # GCP project owning the database. Can be a literal project ID or a
    # reference to a GcpProject resource. If omitted, the provider's default
    # project is used. Changing it replaces the resource.
    # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
    project_id = optional(string, "")

    # The Firestore database the field belongs to: the database name (a
    # GcpFirestoreDatabase reference resolves to it). Empty falls back to the
    # project's "(default)" database. Changing it replaces the resource.
    # Accepts a literal value or a reference in the manifest; the CLI resolves it to a plain string before the module runs.
    database = optional(string, "")

    # The collection group the field belongs to: the collection ID shared by
    # every collection with that ID anywhere in the database (e.g.
    # "sessions"). In a Datastore-mode database this is the kind. Changing it
    # replaces the resource.
    collection = string

    # The field path within each document, dot-separated for a nested map
    # field (e.g. "expiresAt" or "audit.updatedAt"); a segment holding
    # characters other than letters, digits and underscores is quoted in
    # backticks as Firestore field paths require. "*" names the collection
    # group's wildcard field: index_config there sets the default
    # single-field indexes for every field of the group that has no override
    # of its own. Changing it replaces the resource.
    field = string

    # The field's single-field index settings. Leave it unset and the field
    # keeps the indexes it inherits (the database's automatic indexes, or
    # the collection group's "*" override). Declare it and the field's
    # indexes become exactly what it lists: either the indexes in `indexes`,
    # or none at all with `exempt: true`.
    #
    # Standard-edition databases only: Enterprise-edition databases declare
    # single-field indexes as GcpFirestoreIndex resources. Updates in place;
    # Firestore rebuilds the field's indexes in the background.
    index_config = optional(object({
      # The single-field indexes the field keeps, replacing the inherited
      # ones. Each index is one ordering (ASCENDING or DESCENDING) or the
      # array-contains index, at collection or collection-group scope. List
      # every index the field's queries need: an inherited index not listed
      # here is dropped.
      indexes = optional(list(object({
        # An ordered index serving equality, range (<, <=, >, >=), != and
        # orderBy queries on the field: ASCENDING or DESCENDING.
        order = optional(string, "")

        # CONTAINS declares the array-contains index, serving array-contains
        # and array-contains-any queries on an array field.
        array_config = optional(string, "")

        # Which queries the index serves.
        # COLLECTION: queries against one collection at a time (the default
        #   when empty).
        # COLLECTION_GROUP: collection-group queries across every collection
        #   with this ID anywhere in the database. Firestore never creates these
        #   automatically, so a collection-group query on the field needs one
        #   declared here.
        query_scope = optional(string, "")
      })), [])
    }))

    # The field's time-to-live policy. Declare it and the field becomes the
    # collection group's TTL field: a document whose value for this field is
    # a timestamp expires at that moment (plus expiration_offset, when set)
    # and Firestore deletes it in the background, typically within 24 hours
    # after expiry. A document whose value is missing or is not a timestamp
    # never expires. Leave it unset and the field carries no TTL policy (an
    # existing one is turned off).
    #
    # Works on every edition. A collection group has at most one TTL field,
    # and the "*" wildcard field cannot carry one. Turning TTL on or off
    # updates the field in place; Google then works through existing
    # documents in the background (Google reports the policy CREATING
    # until it finishes, then ACTIVE).
    ttl_config = optional(object({
      # Whether the TTL policy is on. Unset means on: declaring ttl_config
      # turns TTL on, and this switch lets a manifest keep the block while
      # saying the policy is off.
      enabled = optional(bool)

      # Time added to the field's timestamp to get the document's expiry, as
      # whole seconds followed by "s", from "1s" to "2147483647s" (about 68
      # years); for example "2592000s" keeps each document 30 days past the
      # timestamp it carries. Empty means no offset: the timestamp itself is
      # the expiry.
      #
      # Changing it replaces the resource (the field's settings are reset,
      # then written again). Once an offset is live, removing it from the
      # manifest keeps the live offset, because the provider reads it back
      # and treats an empty value as "keep what is there"; to clear it,
      # apply once with TTL off (enabled: false), then turn TTL back on
      # without an offset.
      expiration_offset = optional(string, "")
    }))

    # If true, the deploy returns as soon as Google accepts the change
    # instead of waiting for the operation that applies it (an index build
    # or a TTL rollout over existing documents can take a while on a large
    # collection). The settings take effect only once that operation
    # finishes; use it when the caller tracks readiness itself.
    skip_wait = optional(bool, false)

    # Deletion policy - what happens when this resource is destroyed:
    #   ""        -- same as "DELETE" (provider default)
    #   "DELETE"  -- the field's settings are reset: it returns to the
    #                inherited indexes and its TTL policy is turned off
    #   "PREVENT" -- destroy FAILS; protects a TTL policy or an index
    #                exemption that a production workload depends on
    #   "ABANDON" -- the resource is removed from management and the field
    #                keeps its settings in GCP
    deletion_policy = optional(string, "")
  })
}
