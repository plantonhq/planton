locals {
  # The AWS user group id is create-time immutable -- metadata.name is the
  # naming basis both engines share so a manifest deploys identically on either.
  user_group_id = var.metadata.name

  # Membership refs arrive pre-flattened to plain user ids (the generator
  # contract lowers StringValueOrRef to string; the platform resolves
  # valueFrom before the module runs).
  user_ids = coalesce(try(var.spec.user_ids, []), [])

  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsElasticacheUserGroup"
    "planton.dev/id"   = var.metadata.id
  }
}
