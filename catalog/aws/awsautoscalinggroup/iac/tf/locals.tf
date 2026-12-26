locals {
  group_name = var.metadata.name

  # Resource-identity tags, matching the Pulumi module key-for-key. On an
  # auto-scaling group these are emitted through the native tag blocks with
  # propagate_at_launch=true, so every launched instance carries them --
  # fleet members never escape cost-allocation and orphan-cleanup queries.
  aws_tags = {
    "Name"             = local.group_name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsAutoScalingGroup"
    "planton.dev/id"   = var.metadata.id
  }
}
