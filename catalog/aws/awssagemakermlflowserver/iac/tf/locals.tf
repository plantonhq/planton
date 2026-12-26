locals {
  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsSagemakerMlflowServer"
    "planton.dev/id"   = var.metadata.id
  }

  # The server's AWS name derives from metadata.name.
  tracking_server_name = var.metadata.name
}
