locals {
  # The database's cloud name is the resource's metadata.name. Glue database
  # names are create-time-immutable (changing the name replaces the database)
  # and AWS rejects uppercase characters -- the name is passed verbatim, never
  # silently transformed. Same basis as the Pulumi module.
  database_name = var.metadata.name

  # Canonical six-key resource-identity map, matching the Pulumi module
  # key-for-key (Name + the planton.ai identity keys). Identity tagging is
  # the only tagging surface this module manages; user-defined custom tags
  # are a platform-wide concern, not per-kind spec surface. (Tags land on
  # the Glue resource itself; the spec's `parameters` map is catalog
  # metadata inside the database, a different surface.)
  tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsGlueCatalogDatabase"
    "planton.dev/id"   = var.metadata.id
  }

  # Shape switches: a database is exactly one of regular / resource link /
  # federated (spec CEL enforces the exclusivity); the grants list rides on
  # the regular shape.
  has_target_database    = var.spec.target_database != null
  has_federated_database = var.spec.federated_database != null
}
