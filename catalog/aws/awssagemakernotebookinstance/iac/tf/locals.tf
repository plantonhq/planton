locals {
  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsSagemakerNotebookInstance"
    "planton.dev/id"   = var.metadata.id
  }

  # The instance's AWS name derives from metadata.name; the folded
  # lifecycle configuration rides a stable derived name.
  notebook_name         = var.metadata.name
  lifecycle_config_name = "${var.metadata.name}-lifecycle"

  has_lifecycle = var.spec.lifecycle_config != null
}
