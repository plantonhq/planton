locals {
  # Resource-identity tags match the Pulumi module key-for-key. Only
  # the account-scoped rule resource is taggable - the organization
  # rule resources carry no tags in the provider.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsConfigRule"
    "planton.dev/id"   = var.metadata.id
  }
}
