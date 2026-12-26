locals {
  # The workgroup name is metadata.name -- create-only in AWS, and the
  # basis both engines share so a manifest deploys identically on either.
  workgroup_name = var.metadata.name

  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsRedshiftServerlessWorkgroup"
    "planton.dev/id"   = var.metadata.id
  }
}
