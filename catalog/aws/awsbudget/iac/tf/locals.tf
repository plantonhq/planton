locals {
  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsBudget"
    "planton.dev/id"   = var.metadata.id
  }

  # Actions are keyed by their spec name - the for_each key and the
  # outputs-map key (duplicate names are spec-rejected).
  actions_by_name = { for a in var.spec.actions : a.name => a }
}
