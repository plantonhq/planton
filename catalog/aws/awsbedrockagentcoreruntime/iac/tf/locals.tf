locals {
  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsBedrockAgentCoreRuntime"
    "planton.dev/id"   = var.metadata.id
  }

  # Optional single-entry surfaces render only when declared.
  has_code_artifact = var.spec.artifact.code != null
  has_lifecycle     = var.spec.lifecycle != null
  has_jwt           = var.spec.custom_jwt_authorizer != null

  # Endpoints keyed by their stable entry names (the for_each keys both
  # engines share and the output map keys).
  endpoints = { for e in var.spec.endpoints : e.name => e }
}
