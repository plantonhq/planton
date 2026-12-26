locals {
  # The group name is metadata.name -- create-only in AWS (ForceNew), and the
  # basis both engines share so a manifest deploys identically on either.
  security_group_name = var.metadata.name

  # Description is required by AWS and immutable after creation.
  description = var.spec.description

  # VPC ID (already resolved from the reference before the module runs).
  vpc_id = var.spec.vpc_id

  # Additional VPCs the group is shared into (already resolved to literal
  # vpc-... ids). Empty entries are dropped defensively.
  additional_vpc_ids = [for v in try(var.spec.additional_vpc_ids, []) : v if v != ""]

  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsSecurityGroup"
    "planton.dev/id"   = var.metadata.id
  }
}
