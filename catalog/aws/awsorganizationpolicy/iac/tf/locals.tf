locals {
  # Resource-identity tags match the Pulumi module key-for-key. The
  # policy is the kind's one taggable surface (attachments are
  # untaggable).
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsOrganizationPolicy"
    "planton.dev/id"   = var.metadata.id
  }

  # Attachments key by their resolved target (each imports as
  # "{target_id}:{policy_id}").
  attachments = {
    for a in var.spec.attachments : a.target_id => a
  }
}
