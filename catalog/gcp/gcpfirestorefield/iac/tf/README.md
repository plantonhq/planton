# Terraform module for GcpFirestoreField

Configures a `google_firestore_field` from the validated protobuf spec. Enables `firestore.googleapis.com` automatically.

Covers the full field surface: the single-field index configuration (a list of ordered or array-contains indexes at collection or collection-group scope, or `exempt` rendered as an index configuration with no indexes), the TTL policy with its optional expiration offset (rendered only while `ttl_config` is declared and not switched off), `skip_wait`, and the `deletion_policy` destroy guard (PREVENT fails destroys; ABANDON unmanages without resetting).

Destroy resets the field rather than deleting it: Firestore fields cannot be deleted, so the provider clears the index and TTL configuration. A replacement keeps OpenTofu's default destroy-then-create order, because the replacement is the same Firestore field.

See the kind's [README](../../README.md) for the full configuration reference.
