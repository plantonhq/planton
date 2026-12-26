locals {
  # Resource-identity tags match the Pulumi module key-for-key. They
  # land on the OWNED GROUP only - the schedule itself is untaggable
  # at AWS (the deliberate tag-convention absence).
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsEventBridgeScheduler"
    "planton.dev/id"   = var.metadata.id
  }
}
