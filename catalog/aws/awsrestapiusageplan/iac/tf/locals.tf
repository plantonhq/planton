locals {
  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsRestApiUsagePlan"
    "planton.dev/id"   = var.metadata.id
  }

  # Keys keyed by their stable entry names (the for_each keys both
  # engines share and the output map keys).
  api_keys = { for k in var.spec.api_keys : k.name => k }
}
