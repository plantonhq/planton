locals {
  # metadata.name drives the Name identity tag -- KMS keys have no AWS name,
  # only a generated ID/ARN.
  key_name = var.metadata.name

  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsKmsKey"
    "planton.dev/id"   = var.metadata.id
  }

  # Aliases keyed by name so each materializes as its own resource and list
  # edits add/remove in place. CEL enforces name uniqueness.
  aliases = { for a in coalesce(var.spec.aliases, []) : a => a }
}
