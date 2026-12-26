locals {
  # The provisioned model name is metadata.name -- the naming basis both
  # engines share.
  provisioned_model_name = var.metadata.name

  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsBedrockProvisionedThroughput"
    "planton.dev/id"   = var.metadata.id
  }
}
