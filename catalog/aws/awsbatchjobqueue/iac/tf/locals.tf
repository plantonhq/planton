locals {
  # Resource-identity tags follow the catalog convention.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsBatchJobQueue"
    "planton.dev/id"   = var.metadata.id
  }
}
