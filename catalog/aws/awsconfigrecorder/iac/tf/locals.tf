locals {
  # Resource-identity tags match the Pulumi module key-for-key. None of
  # the four resources this module manages carries tags in the provider
  # (the recorder family is untagged AWS surface) -- the map exists for
  # convention and future taggable satellites.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsConfigRecorder"
    "planton.dev/id"   = var.metadata.id
  }
}
