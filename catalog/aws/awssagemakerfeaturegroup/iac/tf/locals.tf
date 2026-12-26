locals {
  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsSagemakerFeatureGroup"
    "planton.dev/id"   = var.metadata.id
  }

  # The group's AWS name derives from metadata.name.
  feature_group_name = var.metadata.name

  has_online  = var.spec.online_store != null
  has_offline = var.spec.offline_store != null
}
