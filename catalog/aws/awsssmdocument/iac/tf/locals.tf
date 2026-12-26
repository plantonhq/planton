locals {
  # The AWS document name is metadata.name on both engines (document
  # names allow letters, digits, underscores, hyphens, and periods -
  # hyphenated names fit). Changing it forces replacement.
  document_name = var.metadata.name

  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsSsmDocument"
    "planton.dev/id"   = var.metadata.id
  }
}
