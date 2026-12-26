locals {
  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsSagemakerMlflowApp"
    "planton.dev/id"   = var.metadata.id
  }

  # The app's AWS name derives from metadata.name (updateable in place -
  # the ARN, not the name, is the app's identity).
  app_name = var.metadata.name
}
