locals {
  # The profile name is metadata.name -- the naming basis both engines
  # share. AWS allows 1-64 characters.
  profile_name = var.metadata.name

  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsBedrockInferenceProfile"
    "planton.dev/id"   = var.metadata.id
  }
}
