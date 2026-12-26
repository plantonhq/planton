locals {
  # Resource-identity tags match the Pulumi module key-for-key. DSQL
  # generates its own cluster identifier, so the Name tag is how
  # humans find this cluster in the console.
  aws_tags = {
    "Name"             = var.metadata.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsAuroraDsql"
    "planton.dev/id"   = var.metadata.id
  }
}
