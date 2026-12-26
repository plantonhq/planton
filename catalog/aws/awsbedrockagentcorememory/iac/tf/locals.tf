locals {
  # Resource-identity tags match the Pulumi module key-for-key.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsBedrockAgentCoreMemory"
    "planton.dev/id"   = var.metadata.id
  }

  # Optional single-entry surfaces render only when declared.
  has_kinesis = var.spec.kinesis_delivery != null

  # Strategies keyed by their stable entry names (the for_each keys both
  # engines share and the output map keys).
  strategies = { for s in var.spec.strategies : s.name => s }
}
