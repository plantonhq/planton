locals {
  # VPC endpoints carry no name parameter in AWS -- identity lives
  # entirely in tags, so the Name tag is what the console displays.
  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsVpcEndpoint"
    "planton.dev/id"   = var.metadata.id
  }
}
